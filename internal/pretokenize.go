package internal

import (
	"strings"
	"unicode"
)

// Hand-written ports of tiktoken's two patterns. Go's regexp has no lookahead or possessive quantifiers, so each
// alternative is matched in order by hand, the way the regex engine tries them.

// r50kPattern is GPT-2's pattern, the pat_str of tiktoken's r50k_base.
const r50kPattern = `'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s`

// cl100kPattern is the pat_str of tiktoken's cl100k_base.
const cl100kPattern = `'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s`

func isLetter(r rune) bool { return unicode.IsLetter(r) }
func isNumber(r rune) bool { return unicode.IsNumber(r) }
func isSpace(r rune) bool  { return unicode.IsSpace(r) }
func isOther(r rune) bool  { return !isSpace(r) && !isLetter(r) && !isNumber(r) }
func isNewline(r rune) bool {
	return r == '\r' || r == '\n'
}

func runLength(rs []rune, from int, class func(rune) bool) int {
	n := 0
	for from+n < len(rs) && class(rs[from+n]) {
		n++
	}
	return n
}

func splitWith(text string, match func(rs []rune, i int) int) []string {
	rs := []rune(text)
	pieces := []string{}
	for i := 0; i < len(rs); {
		n := match(rs, i)
		pieces = append(pieces, string(rs[i:i+n]))
		i += n
	}
	return pieces
}

func splitR50k(text string) []string { return splitWith(text, matchR50k) }

func splitCl100k(text string) []string { return splitWith(text, matchCl100k) }

func matchR50k(rs []rune, i int) int {
	// '(?:[sdmt]|ll|ve|re)
	if n := contractionLength(rs, i, false); n > 0 {
		return n
	}
	// ` ?\p{L}++`, ` ?\p{N}++` and ` ?[^\s\p{L}\p{N}]++`
	start := i
	if rs[i] == ' ' && i+1 < len(rs) {
		start = i + 1
	}
	for _, class := range []func(rune) bool{isLetter, isNumber, isOther} {
		if n := runLength(rs, start, class); n > 0 {
			return start - i + n
		}
	}
	return whitespaceLength(rs, i, false)
}

func matchCl100k(rs []rune, i int) int {
	// '(?i:[sdmt]|ll|ve|re)
	if n := contractionLength(rs, i, true); n > 0 {
		return n
	}
	// [^\r\n\p{L}\p{N}]?+\p{L}++
	if isLetter(rs[i]) {
		return runLength(rs, i, isLetter)
	}
	if !isNewline(rs[i]) && !isNumber(rs[i]) && i+1 < len(rs) && isLetter(rs[i+1]) {
		return 1 + runLength(rs, i+1, isLetter)
	}
	// \p{N}{1,3}+
	if n := runLength(rs, i, isNumber); n > 0 {
		return min(n, 3)
	}
	// ` ?[^\s\p{L}\p{N}]++[\r\n]*+`
	start := i
	if rs[i] == ' ' && i+1 < len(rs) && isOther(rs[i+1]) {
		start = i + 1
	}
	if n := runLength(rs, start, isOther); n > 0 {
		end := start + n
		return end - i + runLength(rs, end, isNewline)
	}
	return whitespaceLength(rs, i, true)
}

// contractionLength matches 's, 'd, 'm, 't, 'll, 've and 're.
func contractionLength(rs []rune, i int, ignoreCase bool) int {
	if rs[i] != '\'' {
		return 0
	}
	equal := func(a, b string) bool {
		if ignoreCase {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	if i+1 < len(rs) {
		for _, suffix := range []string{"s", "d", "m", "t"} {
			if equal(string(rs[i+1]), suffix) {
				return 2
			}
		}
	}
	if i+2 < len(rs) {
		for _, suffix := range []string{"ll", "ve", "re"} {
			if equal(string(rs[i+1:i+3]), suffix) {
				return 3
			}
		}
	}
	return 0
}

// whitespaceLength matches the whitespace alternatives: \s++$, then cl100k_base's \s*[\r\n], then \s+(?!\S)
// and \s.
func whitespaceLength(rs []rune, i int, newlineRule bool) int {
	n := runLength(rs, i, isSpace)
	if n == 0 {
		// Every character is a letter, a number, whitespace or something else, so this can't happen.
		panic("no alternative matched")
	}
	end := i + n
	if end == len(rs) {
		return n
	}
	if newlineRule {
		for k := end - 1; k >= i; k-- {
			if isNewline(rs[k]) {
				return k + 1 - i
			}
		}
	}
	if n > 1 {
		return n - 1
	}
	return 1
}
