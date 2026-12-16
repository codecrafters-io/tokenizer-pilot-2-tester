package internal

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Encode text as bytes
func testEncodeTextAsBytes(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	v := byteValueVocabulary()

	words := randomDistinctWords(3)
	// Two spaces in a row and a space at the end, so a program that splits the text into words and joins them
	// again fails.
	sentence := fmt.Sprintf("%s,  %s %s%s ", capitalized(words[0]), words[1], words[2], random.RandomElementFromArray(punctuation))
	withoutSpaces := strings.ReplaceAll(sentence, " ", "")
	normalized := strings.Join(strings.Fields(sentence), " ")
	// A tab between two words, and one before the last: bytes below 32 are tokens like any other.
	tabWords := randomDistinctWords(3)
	tabbed := fmt.Sprintf("%s\t%s \t%s", tabWords[0], tabWords[1], tabWords[2])
	withoutControl := strings.ReplaceAll(tabbed, "\t", "")

	return runTestCases(program, harness.Logger, []testCase{
		EncodeTestCase{
			Name:       "one token per byte",
			Text:       "hello",
			Expected:   byteValues("hello"),
			Vocabulary: v,
		},
		EncodeTestCase{
			Name:       "spaces and punctuation are bytes too",
			Text:       sentence,
			Expected:   byteValues(sentence),
			Vocabulary: v,
			WrongAnswers: []wrongAnswer{{
				Tokens: byteValues(withoutSpaces),
				Hint:   "Your program left out the spaces. Every byte of the text is a token, spaces included.",
			}, {
				Tokens: byteValues(normalized),
				Hint:   "Your program changed the spaces in the text. Every byte of the text is a token, each space included.",
			}},
		},
		EncodeTestCase{
			Name:       "a tab is a byte too",
			Text:       tabbed,
			Expected:   byteValues(tabbed),
			Vocabulary: v,
			WrongAnswers: []wrongAnswer{{
				Tokens: byteValues(withoutControl),
				Hint:   "Your program left out the tabs. A tab is byte 9, and every byte of the text is a token, including those below 32.",
			}, {
				Tokens: byteValues(strings.Join(strings.Fields(tabbed), " ")),
				Hint:   "Your program changed the whitespace in the text. A tab is byte 9, and every byte of the text is a token.",
			}},
		},
		EncodeTestCase{
			Name:       "empty text gives an empty line",
			Text:       "",
			Expected:   []int{},
			Vocabulary: v,
		},
	})
}

// byteValues is text's UTF-8 bytes as token ids, as the default vocabulary gives each byte its value.
func byteValues(text string) []int {
	tokens := make([]int, len(text))
	for i := 0; i < len(text); i++ {
		tokens[i] = int(text[i])
	}
	return tokens
}

// codePoints is what a learner who takes each character's code point gets.
func codePoints(text string) []int {
	tokens := []int{}
	for _, r := range text {
		tokens = append(tokens, int(r))
	}
	return tokens
}
