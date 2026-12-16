package internal

import (
	"fmt"
	"slices"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

var capitalizedContractions = []string{"DON'T", "I'M", "WE'LL", "YOU'RE", "THEY'VE", "IT'S", "SHE'D", "Don'T", "We'Re"}

// Encode with cl100k_base
func testEncodeWithCl100kBase(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	path, err := program.writeCl100kBaseFile()
	if err != nil {
		return err
	}
	options := tokenizerOptions{Encoding: "cl100k_base", RanksPath: path}
	v := cl100kBaseVocabulary()

	var sentence string
	for {
		sentence = randomCl100kSentence()
		if !slices.Equal(encodeOrdinary(sentence, v, splitCl100k), encodeOrdinary(sentence, v, splitR50k)) {
			break
		}
	}

	return runTestCases(program, harness.Logger, []testCase{
		cl100kCase("a common phrase", "hello world", options, v),
		cl100kCase("letters after punctuation, other scripts and emoji", "hello world!!!? (안녕하세요!) lol123 😉", options, v),
		cl100kCase("capitalized contractions, numbers of more than three digits and newlines", sentence, options, v),
		cl100kCase("whitespace that ends with a newline", "today\n \n", options, v),
	})
}

func cl100kCase(name, text string, options tokenizerOptions, v *Vocabulary) EncodeTestCase {
	return EncodeTestCase{
		Name:          name,
		Options:       options,
		Text:          text,
		Expected:      encodeOrdinary(text, v, splitCl100k),
		Vocabulary:    v,
		SpecialTokens: cl100kSpecialTokens,
		WrongAnswers: []wrongAnswer{{
			Tokens: encodeOrdinary(text, v, splitR50k),
			Hint:   "This is what GPT-2's pattern gives. With --encoding cl100k_base, split the text with cl100k_base's pattern.",
		}},
	}
}

// randomCl100kSentence has a capitalized contraction, numbers of more than three digits, letters after
// punctuation, newlines followed by text and letters that aren't ASCII.
func randomCl100kSentence() string {
	words := randomDistinctWords(3)
	return fmt.Sprintf("%s %s, %s %s\n\n%s (%s)\n  %s%s",
		random.RandomElementFromArray(capitalizedContractions), capitalized(words[0]), randomDigits(random.RandomInt(4, 10)),
		random.RandomElementFromArray(letterWords), words[1], random.RandomElementFromArray(emoji), words[2],
		randomDigits(random.RandomInt(4, 7)))
}
