package internal

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/codecrafters-io/tester-utils/logger"
)

// tokenizerOptions are the flags that pick a vocabulary, in the order every command takes them.
type tokenizerOptions struct {
	// Encoding is "" for GPT-2's pattern, or "cl100k_base".
	Encoding string
	// RanksPath is "" for the default vocabulary, where each byte's id is its value.
	RanksPath      string
	AllowedSpecial bool
}

func (o tokenizerOptions) args(command string) []string {
	args := []string{command}
	if o.Encoding != "" {
		args = append(args, "--encoding", o.Encoding)
	}
	if o.RanksPath != "" {
		args = append(args, "--ranks", o.RanksPath)
	}
	if o.AllowedSpecial {
		args = append(args, "--allowed-special", "all")
	}
	return args
}

// wrongAnswer is what a known mistake gives, and what to tell a learner whose program gives it.
type wrongAnswer struct {
	Tokens []int
	Text   string
	Hint   string
}

// EncodeTestCase runs encode on some text and expects exactly the given token ids.
type EncodeTestCase struct {
	// Name is the mistake this case catches.
	Name          string
	Options       tokenizerOptions
	Text          string
	Expected      []int
	Vocabulary    *Vocabulary
	SpecialTokens map[string]int
	WrongAnswers  []wrongAnswer
}

func (c EncodeTestCase) Run(program *tokenizerProgram, logger *logger.Logger) error {
	logger.Infof("Case: %s", c.Name)
	result, err := program.run(append(c.Options.args("encode"), c.Text)...)
	if err != nil {
		return err
	}
	if err := assertExitedSuccessfully(result); err != nil {
		return err
	}
	line := stdoutLine(result)
	if line == "" && len(c.Expected) > 0 {
		return fmt.Errorf("Expected %s on stdout (%s), got no output", plural(len(c.Expected), "token id"), formatTokens(c.Expected))
	}
	actual, err := parseTokens(line)
	if err != nil {
		return err
	}
	if !slices.Equal(actual, c.Expected) {
		message := tokenMismatch(c.Expected, actual, c.Vocabulary, c.SpecialTokens)
		for _, wrong := range c.WrongAnswers {
			if wrong.Tokens != nil && slices.Equal(actual, wrong.Tokens) {
				message += "\nHint: " + wrong.Hint
				break
			}
		}
		return fmt.Errorf("%s", message)
	}
	logger.Successf("✓ Got %s", plural(len(actual), "expected token"))
	return nil
}

// DecodeTestCase runs decode on some token ids and expects exactly the given text.
type DecodeTestCase struct {
	Name         string
	Options      tokenizerOptions
	Tokens       []int
	Expected     string
	WrongAnswers []wrongAnswer
}

func (c DecodeTestCase) Run(program *tokenizerProgram, logger *logger.Logger) error {
	logger.Infof("Case: %s", c.Name)
	args := c.Options.args("decode")
	for _, token := range c.Tokens {
		args = append(args, strconv.Itoa(token))
	}
	result, err := program.run(args...)
	if err != nil {
		return err
	}
	if err := assertExitedSuccessfully(result); err != nil {
		return err
	}
	actual := stdoutLine(result)
	if actual == "" && c.Expected != "" {
		return fmt.Errorf("Expected %q on stdout, got no output", c.Expected)
	}
	if actual != c.Expected {
		message := textMismatch(c.Expected, actual)
		for _, wrong := range c.WrongAnswers {
			if actual == wrong.Text {
				message += "\nHint: " + wrong.Hint
				break
			}
		}
		return fmt.Errorf("%s", message)
	}
	logger.Successf("✓ Got %q", actual)
	return nil
}

// RefusalTestCase runs encode on text with a special token in it, without --allowed-special, and expects the
// program to fail with an error that names the token, as tiktoken's encode raises one.
type RefusalTestCase struct {
	Name         string
	Options      tokenizerOptions
	Text         string
	SpecialToken string
}

func (c RefusalTestCase) Run(program *tokenizerProgram, logger *logger.Logger) error {
	logger.Infof("Case: %s", c.Name)
	result, err := program.run(append(c.Options.args("encode"), c.Text)...)
	if err != nil {
		return err
	}
	if result.ExitCode == 0 {
		return fmt.Errorf("Expected a non-zero exit code, because the text contains the special token %s and --allowed-special all wasn't passed, got 0 (stdout: %q)", c.SpecialToken, stdoutLine(result))
	}
	output := string(result.Stdout) + string(result.Stderr)
	if !strings.Contains(output, c.SpecialToken) {
		return fmt.Errorf("Expected an error message that names the special token %s, got stdout %q and stderr %q", c.SpecialToken, string(result.Stdout), string(result.Stderr))
	}
	logger.Successf("✓ Exited with code %d and an error that names %s", result.ExitCode, c.SpecialToken)
	return nil
}

type testCase interface {
	Run(program *tokenizerProgram, logger *logger.Logger) error
	options() tokenizerOptions
}

func (c EncodeTestCase) options() tokenizerOptions  { return c.Options }
func (c DecodeTestCase) options() tokenizerOptions  { return c.Options }
func (c RefusalTestCase) options() tokenizerOptions { return c.Options }

// runTestCase runs one case. When it fails with a ranks file the test wrote, it logs the whole file, since the
// file is removed when the test ends and its single bytes have random ranks.
func runTestCase(program *tokenizerProgram, logger *logger.Logger, c testCase) error {
	err := c.Run(program, logger)
	if err != nil && c.options().RanksPath != "" {
		program.logRanksFile(c.options().RanksPath)
	}
	return err
}

func runTestCases(program *tokenizerProgram, logger *logger.Logger, cases []testCase) error {
	for _, c := range cases {
		if err := runTestCase(program, logger, c); err != nil {
			return err
		}
	}
	return nil
}
