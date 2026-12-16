package internal

import (
	"fmt"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Handle special tokens
func testHandleSpecialTokens(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	path, err := program.writeCl100kBaseFile()
	if err != nil {
		return err
	}
	options := tokenizerOptions{Encoding: "cl100k_base", RanksPath: path}
	allowed := tokenizerOptions{Encoding: "cl100k_base", RanksPath: path, AllowedSpecial: true}
	v := cl100kBaseVocabulary()

	// The other special tokens. Every run encodes and decodes all of them, so a program that leaves one out or
	// gives one the wrong id fails every time. Only the refusal case picks one at random.
	others := random.ShuffleArray([]string{"<|fim_prefix|>", "<|fim_middle|>", "<|fim_suffix|>", "<|endofprompt|>"})
	words := randomDistinctWords(5)
	mixed := fmt.Sprintf("%s %s%s\n%s <|endoftext|>%s%s %s%s", capitalized(words[0]), words[1], others[0], words[2],
		others[1], others[2], words[3], others[3])
	refused := fmt.Sprintf("%s %s %s", words[4], random.RandomElementFromArray(others), words[0])
	decoded := fmt.Sprintf("%s<|endoftext|>%s %s%s%s\n%s%s", capitalized(words[1]), others[0], words[2], others[1],
		others[2], words[3], others[3])
	decodedTokens := encodeAllowingSpecial(decoded, v, splitCl100k, cl100kSpecialTokens)

	return runTestCases(program, harness.Logger, []testCase{
		specialCase("a special token becomes its id", "hello <|endoftext|>", allowed, v),
		specialCase("every special token, next to other text", mixed, allowed, v),
		RefusalTestCase{
			Name:         "a special token isn't allowed by default",
			Options:      options,
			Text:         "hello <|endoftext|>",
			SpecialToken: "<|endoftext|>",
		},
		RefusalTestCase{
			Name:         "the error names the special token it found",
			Options:      options,
			Text:         refused,
			SpecialToken: findSpecialTokenIn(refused),
		},
		DecodeTestCase{
			Name:     "decode a special token's id",
			Options:  options,
			Tokens:   []int{15339, 100257},
			Expected: "hello<|endoftext|>",
		},
		DecodeTestCase{
			Name:     "decode every special token among other tokens",
			Options:  options,
			Tokens:   decodedTokens,
			Expected: decoded,
		},
	})
}

func specialCase(name, text string, options tokenizerOptions, v *Vocabulary) EncodeTestCase {
	return EncodeTestCase{
		Name:          name,
		Options:       options,
		Text:          text,
		Expected:      encodeAllowingSpecial(text, v, splitCl100k, cl100kSpecialTokens),
		Vocabulary:    v,
		SpecialTokens: cl100kSpecialTokens,
		WrongAnswers: []wrongAnswer{
			{
				Tokens: encodeOrdinary(text, v, splitCl100k),
				Hint:   "Your program encoded the special tokens as ordinary text. With --allowed-special all, each special token becomes its own id.",
			},
			{
				Tokens: encodeAllowingSpecial(text, v, splitCl100k, withSpecialToken("<|endofprompt|>", 100261)),
				Hint:   "Your program gave <|endofprompt|> the id 100261, the one after <|fim_suffix|>. In cl100k_base, <|endofprompt|> is 100276.",
			},
		},
	}
}

func findSpecialTokenIn(text string) string {
	_, special := findSpecialToken(text, cl100kSpecialTokens)
	return special
}

// withSpecialToken is cl100k_base's special tokens with one of them given another id, as a wrong answer.
func withSpecialToken(special string, id int) map[string]int {
	tokens := map[string]int{}
	for k, v := range cl100kSpecialTokens {
		tokens[k] = v
	}
	tokens[special] = id
	return tokens
}
