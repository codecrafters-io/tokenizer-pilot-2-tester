package internal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/tester-utils/executable"
)

// stdoutLine is stdout with exactly one trailing newline taken off, as every command prints its answer on a
// line of its own.
func stdoutLine(result executable.ExecutableResult) string {
	return strings.TrimSuffix(string(result.Stdout), "\n")
}

func assertExitedSuccessfully(result executable.ExecutableResult) error {
	if result.ExitCode != 0 {
		return fmt.Errorf("Expected your program to exit with code 0, got %d", result.ExitCode)
	}
	return nil
}

// parseTokens reads a line of token ids separated by single spaces.
func parseTokens(line string) ([]int, error) {
	if line == "" {
		return []int{}, nil
	}
	if strings.Contains(line, "\n") {
		return nil, fmt.Errorf("Expected the token ids on one line, got %d lines: %q", strings.Count(line, "\n")+1, line)
	}
	fields := strings.Split(line, " ")
	tokens := make([]int, len(fields))
	for i, field := range fields {
		token, err := strconv.Atoi(field)
		if err != nil || token < 0 || strconv.Itoa(token) != field {
			return nil, fmt.Errorf("Expected token ids separated by single spaces, got %q", line)
		}
		tokens[i] = token
	}
	return tokens, nil
}

// firstDifference is the index where two lists first differ, or -1 when they're equal. When one list is the
// start of the other, it's the shorter one's length.
func firstDifference[T comparable](expected, actual []T) int {
	for i := 0; i < len(expected) || i < len(actual); i++ {
		if i >= len(expected) || i >= len(actual) || expected[i] != actual[i] {
			return i
		}
	}
	return -1
}

func formatTokens(tokens []int) string {
	parts := make([]string, len(tokens))
	for i, token := range tokens {
		parts[i] = strconv.Itoa(token)
	}
	return strings.Join(parts, " ")
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// tokenMismatch says what was expected, what came back and where they first differ, describing each token by
// its bytes.
func tokenMismatch(expected, actual []int, v *Vocabulary, specialTokens map[string]int) string {
	i := firstDifference(expected, actual)
	describe := func(tokens []int) string {
		if i < len(tokens) {
			return v.describeToken(tokens[i], specialTokens)
		}
		return "nothing"
	}
	return fmt.Sprintf("Expected %s: %s\nGot %s: %s\nFirst difference at token #%d: expected %s, got %s",
		plural(len(expected), "token"), formatTokens(expected), plural(len(actual), "token"), formatTokens(actual),
		i+1, describe(expected), describe(actual))
}

// textMismatch says what text was expected, what came back and the first byte where they differ.
func textMismatch(expected, actual string) string {
	i := firstDifference([]byte(expected), []byte(actual))
	describe := func(text string) string {
		if i < len(text) {
			return fmt.Sprintf("byte 0x%02x", text[i])
		}
		return "the end of the output"
	}
	return fmt.Sprintf("Expected %q, got %q\nFirst difference at byte #%d: expected %s, got %s",
		expected, actual, i+1, describe(expected), describe(actual))
}
