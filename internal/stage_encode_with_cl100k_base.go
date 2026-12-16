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

	// A space before a number that isn't an ASCII digit: the space is a piece of its own.
	digitText := differentText(func() string {
		words := randomDistinctWords(2)
		return fmt.Sprintf("%s %s %s", words[0], random.RandomElementFromArray(spacedNonASCIINumbers), words[1])
	}, v, splitCl100kASCIIDigits)
	// A contraction in capitals followed by more letters, as in O'Shea: 'S is a piece of its own.
	capitalText := differentText(func() string {
		words := randomDistinctWords(2)
		return fmt.Sprintf("%s %s %s", capitalized(words[0]), random.RandomElementFromArray(capitalContractionWords), words[1])
	}, v, splitCl100kMatchCase)

	return runTestCases(program, harness.Logger, []testCase{
		cl100kCase("a common phrase", "hello world", options, v),
		cl100kCase("letters after punctuation, other scripts and emoji", "hello world!!!? (안녕하세요!) lol123 😉", options, v),
		cl100kCase("capitalized contractions, numbers of more than three digits and newlines", sentence, options, v),
		cl100kCase("whitespace that ends with a newline", "today\n \n", options, v),
		cl100kCase("numbers include digits that aren't ASCII", digitText, options, v, asciiDigitsHint),
		cl100kCase("contractions in capitals", capitalText, options, v, matchCaseHint),
	})
}

// Words with a contraction in capitals followed by more letters, where matching contractions in lowercase only
// gives other pieces. Each of them gives other tokens in cl100k_base whatever words are around it.
var capitalContractionWords = []string{"O'DELL", "O'Day", "O'Donnell", "O'MEARA", "O'Shea", "O'TOOLE", "O'Toole"}

// Numbers that aren't ASCII digits and that cl100k_base has a token for with a space before them, so a pattern
// that takes them as punctuation gives other tokens.
var spacedNonASCIINumbers = []string{"²", "³", "¹", "½", "¼", "¾"}

// differentText makes text until splitting it the wrong way gives other tokens than cl100k_base's pattern.
func differentText(makeText func() string, v *Vocabulary, wrong Splitter) string {
	for attempt := 0; attempt < 1000; attempt++ {
		text := makeText()
		if !slices.Equal(encodeOrdinary(text, v, splitCl100k), encodeOrdinary(text, v, wrong)) {
			return text
		}
	}
	panic("couldn't make text for this test case")
}

type cl100kMistake struct {
	split Splitter
	hint  string
}

var (
	asciiDigitsHint = cl100kMistake{splitCl100kASCIIDigits, "This is what a pattern that only takes ASCII digits as numbers gives. \\p{N} matches every character that's a number, such as ² and ½."}
	matchCaseHint   = cl100kMistake{splitCl100kMatchCase, "This is what matching contractions in lowercase only gives. cl100k_base's pattern matches them in any case, with (?i:...), so 'S in O'Shea is a piece of its own."}
	gpt2Hint        = cl100kMistake{splitR50k, "This is what GPT-2's pattern gives. With --encoding cl100k_base, split the text with cl100k_base's pattern."}
)

// cl100kCase encodes text with cl100k_base. A case made for one mistake names it first, since other mistakes,
// such as GPT-2's pattern, can give the same tokens.
func cl100kCase(name, text string, options tokenizerOptions, v *Vocabulary, first ...cl100kMistake) EncodeTestCase {
	wrong := []wrongAnswer{}
	for _, mistake := range append(first, gpt2Hint, asciiDigitsHint, matchCaseHint) {
		wrong = append(wrong, wrongAnswer{Tokens: encodeOrdinary(text, v, mistake.split), Hint: mistake.hint})
	}
	return EncodeTestCase{
		Name:          name,
		Options:       options,
		Text:          text,
		Expected:      encodeOrdinary(text, v, splitCl100k),
		Vocabulary:    v,
		SpecialTokens: cl100kSpecialTokens,
		WrongAnswers:  wrong,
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
