package internal

import (
	"slices"
	"strings"
	"unicode/utf8"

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

	// A word with characters of more than one byte, where the right tokens cut one of them in two: a pair that
	// joins a character's first byte to the byte before it outranks the character's own merges.
	splitWord := random.RandomElementFromArray(lowercaseMultiByteWords)
	splitVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		piece := []byte(splitWord)
		starts := characterStarts(splitWord)
		at := random.RandomElementFromArray(starts)
		b.merge(string(piece[at-1:at]), string(piece[at:at+1]))
		for _, r := range splitWord {
			b.learn(string(r), 1)
		}
		b.learn(splitWord, random.RandomInt(2, 4))
		return b.vocabulary, struct{}{}
	}, func(v *Vocabulary, _ struct{}) bool {
		_, whole := v.Rank([]byte(splitWord))
		expected := encodePiece([]byte(splitWord), v)
		return !whole && cutsACharacter(expected, v) && !slices.Equal(expected, mergeFromCharacters(splitWord, v))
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
		{splitVocabulary, func(path string) EncodeTestCase {
			return encodeWordCase("merging starts from bytes, not characters", splitWord, path, splitVocabulary)
		}},
	}
	for _, c := range cases {
		path, err := program.writeRanksFile(c.vocabulary)
		if err != nil {
			return err
		}
		if err := runTestCase(program, logger, c.makeCase(path)); err != nil {
			return err
		}
	}
	return nil
}

// Lowercase words with a character of more than one byte that isn't their first byte.
var lowercaseMultiByteWords = []string{"café", "naïve", "jalapeño", "señor", "crème", "привет", "мир", "γειά", "日本", "東京"}

// characterStarts lists where each character of more than one byte starts in a word, except at its first byte.
func characterStarts(word string) []int {
	starts := []int{}
	for i, r := range word {
		if i > 0 && utf8.RuneLen(r) > 1 {
			starts = append(starts, i)
		}
	}
	return starts
}

// cutsACharacter is whether a token boundary falls inside a character.
func cutsACharacter(tokens []int, v *Vocabulary) bool {
	offset := 0
	whole := decodeTokens(tokens, v, nil)
	for _, token := range tokens[:len(tokens)-1] {
		part, _ := v.Token(token)
		offset += len(part)
		if !utf8.RuneStart(whole[offset]) {
			return true
		}
	}
	return false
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
			{Tokens: mergeFromCharacters(word, v), Hint: "This is what merging from whole characters gives. Start from single bytes, as a token can hold part of a character."},
			{Tokens: mergeRightmostOnTie(piece, v), Hint: "When two pairs join into the same lowest-rank token, merge the leftmost one first."},
			{Tokens: mergeLeftToRight(piece, v), Hint: "This is what merging the leftmost pair that's in the file gives. Merge the pair whose joined bytes have the lowest rank first, wherever it is."},
			{Tokens: longestMatch(piece, v), Hint: "This is what taking the longest token at each step gives. Merge pairs in rank order instead."},
		},
	}
}
