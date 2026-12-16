package internal

import (
	"slices"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Merge byte pairs
func testMergeBytePairs(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	logger := harness.Logger

	// A word that's itself a token, in a vocabulary that also has some of another word's merges.
	wholeWords := randomDistinctWords(2)
	wholeVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		b.learn(wholeWords[1], random.RandomInt(1, 4))
		b.learn(wholeWords[0], 1)
		return b.vocabulary, struct{}{}
	}, func(*Vocabulary, struct{}) bool { return true })

	// A word where merging left to right, or taking the longest token, gives another answer.
	rankWord := randomLowercaseWord()
	rankVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		b.learn(rankWord, random.RandomInt(2, 4))
		for i := 0; i < 2; i++ {
			start := random.RandomInt(0, len(rankWord)-1)
			end := min(len(rankWord), start+random.RandomInt(2, 5))
			b.learn(rankWord[start:end], 1)
		}
		return b.vocabulary, struct{}{}
	}, func(v *Vocabulary, _ struct{}) bool {
		expected := encodePiece([]byte(rankWord), v)
		return len(expected) > 1 &&
			!slices.Equal(expected, mergeLeftToRight([]byte(rankWord), v)) &&
			!slices.Equal(expected, longestMatch([]byte(rankWord), v))
	})

	// Three of a letter, with two of it in the vocabulary and three not.
	letter := string(rune('a' + random.RandomInt(0, 26)))
	tieWord := strings.Repeat(letter, 3)
	tieVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		b.learn(randomLowercaseWord(), 1)
		b.merge(letter, letter)
		return b.vocabulary, struct{}{}
	}, func(v *Vocabulary, _ struct{}) bool {
		_, hasTriple := v.Rank([]byte(tieWord))
		return !hasTriple
	})

	cases := []struct {
		vocabulary *Vocabulary
		makeCase   func(path string) EncodeTestCase
	}{
		{wholeVocabulary, func(path string) EncodeTestCase {
			return encodeWordCase("a word that's itself a token", wholeWords[0], path, wholeVocabulary)
		}},
		{rankVocabulary, func(path string) EncodeTestCase {
			return encodeWordCase("the pair with the lowest rank merges first", rankWord, path, rankVocabulary)
		}},
		{tieVocabulary, func(path string) EncodeTestCase {
			return encodeWordCase("on a tie, the leftmost pair merges", tieWord, path, tieVocabulary)
		}},
	}
	for _, c := range cases {
		path, err := program.writeRanksFile(c.vocabulary)
		if err != nil {
			return err
		}
		if err := c.makeCase(path).Run(program, logger); err != nil {
			return err
		}
	}
	return nil
}

// encodeWordCase encodes one word with a ranks file, and names the merging mistakes whose answers differ.
func encodeWordCase(name, word, path string, v *Vocabulary) EncodeTestCase {
	piece := []byte(word)
	return EncodeTestCase{
		Name:       name,
		Options:    tokenizerOptions{RanksPath: path},
		Text:       word,
		Expected:   encodePiece(piece, v),
		Vocabulary: v,
		WrongAnswers: []wrongAnswer{
			{Tokens: encodeBytesOneByOne(piece, v), Hint: "Your program didn't merge any pairs. Merge adjacent pairs whose joined bytes are in the ranks file until none are."},
			{Tokens: mergeRightmostOnTie(piece, v), Hint: "When two pairs join into the same lowest-rank token, merge the leftmost one first."},
			{Tokens: mergeLeftToRight(piece, v), Hint: "This is what merging the leftmost pair that's in the file gives. Merge the pair whose joined bytes have the lowest rank first, wherever it is."},
			{Tokens: longestMatch(piece, v), Hint: "This is what taking the longest token at each step gives. Merge pairs in rank order instead."},
		},
	}
}
