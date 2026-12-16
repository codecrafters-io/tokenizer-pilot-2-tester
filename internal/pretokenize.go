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

func isLetter(r rune) bool     { return unicode.IsLetter(r) }
func isNumber(r rune) bool     { return unicode.IsNumber(r) }
func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }
func isSpace(r rune) bool      { return unicode.IsSpace(r) }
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

// patternVariant describes a pattern as written, or with one of the changes a learner could make by mistake.
type patternVariant struct {
	// isNumber is \p{N}, or [0-9] for a pattern that only knows ASCII digits.
	isNumber func(rune) bool
	// ignoreCase is whether contractions match in any case, as (?i:...) makes them.
	ignoreCase bool
	// noSpaceBeforeOther leaves out the optional space before punctuation, ` ?` in ` ?[^\s\p{L}\p{N}]++`.
	noSpaceBeforeOther bool
}

func (p patternVariant) isOther(r rune) bool { return !isSpace(r) && !isLetter(r) && !p.isNumber(r) }

var (
	r50kVariant   = patternVariant{isNumber: isNumber}
	cl100kVariant = patternVariant{isNumber: isNumber, ignoreCase: true}
)

func splitR50k(text string) []string { return splitWith(text, r50kVariant.matchR50k) }

func splitCl100k(text string) []string { return splitWith(text, cl100kVariant.matchCl100k) }

// Patterns with a mistake in them, which the stages make sure give other tokens than the real ones.

// splitR50kASCIIDigits is GPT-2's pattern with [0-9] for \p{N}.
func splitR50kASCIIDigits(text string) []string {
	return splitWith(text, patternVariant{isNumber: isASCIIDigit}.matchR50k)
}

// splitR50kNoSpaceBeforePunctuation is GPT-2's pattern with [^\s\p{L}\p{N}]++ for ` ?[^\s\p{L}\p{N}]++`.
func splitR50kNoSpaceBeforePunctuation(text string) []string {
	return splitWith(text, patternVariant{isNumber: isNumber, noSpaceBeforeOther: true}.matchR50k)
}

// splitR50kIgnoreCase is GPT-2's pattern with its contractions matched in any case, as cl100k_base's are.
func splitR50kIgnoreCase(text string) []string {
	return splitWith(text, patternVariant{isNumber: isNumber, ignoreCase: true}.matchR50k)
}

// splitCl100kASCIIDigits is cl100k_base's pattern with [0-9] for \p{N}.
func splitCl100kASCIIDigits(text string) []string {
	return splitWith(text, patternVariant{isNumber: isASCIIDigit, ignoreCase: true}.matchCl100k)
}

// splitCl100kMatchCase is cl100k_base's pattern with its contractions matched in lowercase only, as GPT-2's are.
func splitCl100kMatchCase(text string) []string {
	return splitWith(text, patternVariant{isNumber: isNumber}.matchCl100k)
}

func (p patternVariant) matchR50k(rs []rune, i int) int {
	// '(?:[sdmt]|ll|ve|re)
	if n := contractionLength(rs, i, p.ignoreCase); n > 0 {
		return n
	}
	// ` ?\p{L}++`, ` ?\p{N}++` and ` ?[^\s\p{L}\p{N}]++`
	afterSpace := i
	if rs[i] == ' ' && i+1 < len(rs) {
		afterSpace = i + 1
	}
	for k, class := range []func(rune) bool{isLetter, p.isNumber, p.isOther} {
		start := afterSpace
		if k == 2 && p.noSpaceBeforeOther {
			start = i
		}
		if n := runLength(rs, start, class); n > 0 {
			return start - i + n
		}
	}
	return whitespaceLength(rs, i, false)
}

func (p patternVariant) matchCl100k(rs []rune, i int) int {
	isNumber, isOther := p.isNumber, p.isOther
	// '(?i:[sdmt]|ll|ve|re)
	if n := contractionLength(rs, i, p.ignoreCase); n > 0 {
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
