package internal

import (
	"unicode/utf8"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Words whose last character of more than one byte isn't their first character.
var wordsWithMultiByteCharacters = []string{"café", "naïve", "jalapeño", "señor", "crème", "日本", "東京", "привет", "γειά"}

type ranksFileTokens struct {
	word, spelled, split string
	parts                [][]byte
	splitParts           [2]string
}

// Read a ranks file
func testReadARanksFile(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)

	v, t := generate(func() (*Vocabulary, ranksFileTokens) {
		words := randomDistinctWords(2)
		t := ranksFileTokens{word: words[0], spelled: capitalized(words[1]) + random.RandomElementFromArray(punctuation)}
		b := newVocabularyBuilder()
		b.learn(t.word, 2)
		t.parts = bytePairMerge([]byte(t.word), b.vocabulary)
		b.learn(t.word, 1)

		// One token ends after the first byte of the last character of more than one byte, and the next holds the
		// rest of it.
		t.split = random.RandomElementFromArray(wordsWithMultiByteCharacters)
		cut := 0
		for i, r := range t.split {
			if utf8.RuneLen(r) > 1 {
				cut = i + 1
			}
		}
		t.splitParts = [2]string{t.split[:cut], t.split[cut:]}
		b.learn(t.splitParts[0], 1)
		b.learn(t.splitParts[1], 1)
		return b.vocabulary, t
	}, func(v *Vocabulary, t ranksFileTokens) bool {
		return len(t.parts) == 2
	})

	path, err := program.writeRanksFile(v)
	if err != nil {
		return err
	}
	options := tokenizerOptions{RanksPath: path}

	merged := append(ranksOf(t.parts, v), v.MustRank([]byte(" ")), v.MustRank([]byte(t.word)))
	spelled := encodeBytesOneByOne([]byte(t.spelled), v)
	splitTokens := []int{v.MustRank([]byte(t.splitParts[0])), v.MustRank([]byte(t.splitParts[1]))}
	// The token that ends partway through a character, then a space and a word: the character is cut off.
	cutOffTokens := []int{v.MustRank([]byte(t.splitParts[0])), v.MustRank([]byte(" ")), v.MustRank([]byte(t.word))}
	cutOffBytes := []byte(t.splitParts[0] + " " + t.word)
	complete := t.splitParts[0][:len(t.splitParts[0])-1]

	return runTestCases(program, harness.Logger, []testCase{
		DecodeTestCase{
			Name:         "tokens of more than one byte",
			Options:      options,
			Tokens:       merged,
			Expected:     t.word + " " + t.word,
			WrongAnswers: []wrongAnswer{byteValueMistake(merged, v)},
		},
		DecodeTestCase{
			Name:         "single bytes have the file's ranks, not their byte values",
			Options:      options,
			Tokens:       spelled,
			Expected:     t.spelled,
			WrongAnswers: []wrongAnswer{byteValueMistake(spelled, v)},
		},
		DecodeTestCase{
			Name:     "a token that ends partway through a character",
			Options:  options,
			Tokens:   splitTokens,
			Expected: t.split,
			WrongAnswers: []wrongAnswer{byteValueMistake(splitTokens, v), {
				Text: perTokenText(splitTokens, v),
				Hint: "Your program decoded each token to text on its own. Join all the tokens' bytes first, then decode them as UTF-8.",
			}},
		},
		DecodeTestCase{
			Name:     "invalid UTF-8 from a ranks file becomes U+FFFD",
			Options:  options,
			Tokens:   cutOffTokens,
			Expected: lossyUTF8(cutOffBytes),
			WrongAnswers: []wrongAnswer{byteValueMistake(cutOffTokens, v), {
				Text: complete + " " + t.word,
				Hint: "Your program dropped the byte that starts a cut-off character. Replace it with U+FFFD (�), as decode does without --ranks.",
			}},
		},
	})
}

// encodeBytesOneByOne is each byte's own token, with no merges.
func encodeBytesOneByOne(text []byte, v *Vocabulary) []int {
	tokens := make([]int, len(text))
	for i := range text {
		tokens[i] = v.MustRank(text[i : i+1])
	}
	return tokens
}

// byteValueMistake is what a program that takes ids below 256 as byte values decodes.
func byteValueMistake(tokens []int, v *Vocabulary) wrongAnswer {
	data := []byte{}
	for _, token := range tokens {
		if token < 256 {
			data = append(data, byte(token))
		} else {
			data = append(data, decodeTokens([]int{token}, v, nil)...)
		}
	}
	return wrongAnswer{
		Text: lossyUTF8(data),
		Hint: "Your program used each id below 256 as a byte value. Look up every id in the ranks file, as cl100k_base doesn't rank a byte by its value either.",
	}
}
