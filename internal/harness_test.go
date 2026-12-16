package internal

import (
	"slices"
	"strings"
	"testing"

	"github.com/codecrafters-io/tester-utils/random"
)

func TestParseTokens(t *testing.T) {
	cases := []struct {
		line   string
		tokens []int
		ok     bool
	}{
		{"", []int{}, true},
		{"104 101", []int{104, 101}, true},
		{"0", []int{0}, true},
		{"104  101", nil, false},
		{"104 101 ", nil, false},
		{" 104", nil, false},
		{"104,101", nil, false},
		{"[104, 101]", nil, false},
		{"104\n101", nil, false},
		{"-1", nil, false},
		{"0104", nil, false},
	}
	for _, c := range cases {
		tokens, err := parseTokens(c.line)
		if c.ok != (err == nil) || !slices.Equal(tokens, c.tokens) {
			t.Errorf("parseTokens(%q) = %v, %v", c.line, tokens, err)
		}
	}

	// The error names the id that isn't a plain number, and says why when it's a number written another way.
	messages := map[string]string{
		"0104 0101":   `token #1 is "0104", which has a leading zero`,
		"104 +101":    `token #2 is "+101", which has a sign`,
		"104 -1":      `token #2 is "-1", which has a sign`,
		"104 10x":     `token #2 is "10x". Got`,
		"104,101":     `token #1 is "104,101". Got`,
		"104  101":    "separated by single spaces",
		"104 101 ":    "separated by single spaces",
		"104 101 00":  `token #3 is "00", which has a leading zero`,
		"[104, 101]":  `token #1 is "[104,"`,
		"104\n101":    "on one line",
		"104 0x68 99": `token #2 is "0x68". Got`,
	}
	for line, expected := range messages {
		_, err := parseTokens(line)
		if err == nil || !strings.Contains(err.Error(), expected) {
			t.Errorf("parseTokens(%q): expected an error with %q, got %v", line, expected, err)
		}
	}
}

func TestFirstDifference(t *testing.T) {
	cases := []struct {
		expected, actual []int
		at               int
	}{
		{[]int{1, 2, 3}, []int{1, 2, 3}, -1},
		{[]int{1, 2, 3}, []int{1, 5, 3}, 1},
		{[]int{1, 2, 3}, []int{1, 2}, 2},
		{[]int{1}, []int{1, 2}, 1},
		{[]int{}, []int{}, -1},
		{[]int{}, []int{7}, 0},
	}
	for _, c := range cases {
		if at := firstDifference(c.expected, c.actual); at != c.at {
			t.Errorf("firstDifference(%v, %v) = %d, expected %d", c.expected, c.actual, at, c.at)
		}
	}
}

func TestTokenMismatchNamesTheFirstDifference(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("ll"), 300)
	message := tokenMismatch([]int{104, 101, 108, 108, 111}, []int{104, 101, 300, 111}, v, nil)
	expected := "Expected 5 tokens: 104 101 108 108 111\nGot 4 tokens: 104 101 300 111\nFirst difference at token #3: expected 108 (\"l\"), got 300 (\"ll\")"
	if message != expected {
		t.Errorf("got %q", message)
	}
	message = tokenMismatch([]int{15339, 100257}, []int{15339}, v, cl100kSpecialTokens)
	if !strings.HasSuffix(message, "token #2: expected 100257 (\"<|endoftext|>\"), got nothing") {
		t.Errorf("got %q", message)
	}
	if message := textMismatch("h�", "h"); !strings.HasSuffix(message, "byte #2: expected byte 0xef, got the end of the output") {
		t.Errorf("got %q", message)
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"hello":               "hello",
		"--ranks":             "--ranks",
		"/tmp/a/b.tiktoken":   "/tmp/a/b.tiktoken",
		"":                    "''",
		"hello world":         "'hello world'",
		"it's 42!":            `'it'\''s 42!'`,
		"today\n \n":          `$'today\n \n'`,
		"it's\n":              `$'it\'s\n'`,
		"héllo":               "'héllo'",
		"hello <|endoftext|>": "'hello <|endoftext|>'",
	}
	for arg, expected := range cases {
		if got := shellQuote(arg); got != expected {
			t.Errorf("shellQuote(%q) = %s, expected %s", arg, got, expected)
		}
	}
}

func TestOptionsGiveFlagsInOrder(t *testing.T) {
	args := tokenizerOptions{Encoding: "cl100k_base", RanksPath: "f", AllowedSpecial: true}.args("encode")
	if strings.Join(args, " ") != "encode --encoding cl100k_base --ranks f --allowed-special all" {
		t.Errorf("got %v", args)
	}
	if args := (tokenizerOptions{}).args("decode"); !slices.Equal(args, []string{"decode"}) {
		t.Errorf("got %v", args)
	}
}

func TestBytePairMergeExamples(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("aa"), 256)
	// The leftmost pair wins a tie: aa then a, not a then aa.
	if got := encodePiece([]byte("aaa"), v); !slices.Equal(got, []int{256, 'a'}) {
		t.Errorf("aaa: got %v", got)
	}
	if got := mergeRightmostOnTie([]byte("aaa"), v); !slices.Equal(got, []int{'a', 256}) {
		t.Errorf("aaa rightmost: got %v", got)
	}
	// bc has the lowest rank, so it merges before ab, and abcd isn't ab cd.
	v.Add([]byte("bc"), 257)
	v.Add([]byte("ab"), 258)
	v.Add([]byte("cd"), 259)
	if got := encodePiece([]byte("abcd"), v); !slices.Equal(got, []int{'a', 257, 'd'}) {
		t.Errorf("abcd: got %v", got)
	}
	if got := mergeLeftToRight([]byte("abcd"), v); !slices.Equal(got, []int{258, 259}) {
		t.Errorf("abcd left to right: got %v", got)
	}
	if got := longestMatch([]byte("abcd"), v); !slices.Equal(got, []int{258, 259}) {
		t.Errorf("abcd longest: got %v", got)
	}
}

func TestVocabularyBuilderLearnsWords(t *testing.T) {
	random.Init()
	for i := 0; i < 200; i++ {
		b := newVocabularyBuilder()
		word := randomLowercaseWord()
		parts := random.RandomInt(1, 4)
		b.learn(word, parts)
		if got := len(bytePairMerge([]byte(word), b.vocabulary)); got > parts {
			t.Fatalf("%q merges into %d parts, expected at most %d", word, got, parts)
		}
		seen := map[int]bool{}
		for b2 := 0; b2 < 256; b2++ {
			rank := b.vocabulary.MustRank([]byte{byte(b2)})
			if rank < 0 || rank > 255 || seen[rank] {
				t.Fatalf("single byte %d has rank %d", b2, rank)
			}
			seen[rank] = true
		}
	}
}

func TestIsConsistent(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("ab"), 256)
	v.Add([]byte("abc"), 257)
	if !isConsistent(v) {
		t.Error("expected a vocabulary built by merges to be consistent")
	}
	// xyz can't be reached by merging, as neither xy nor yz is a token.
	v.Add([]byte("xyz"), 258)
	if isConsistent(v) {
		t.Error("expected xyz to make the vocabulary inconsistent")
	}
}

func TestSplitExamples(t *testing.T) {
	cases := []struct {
		text  string
		split func(string) []string
		want  []string
	}{
		{"hello world", splitR50k, []string{"hello", " world"}},
		{"it's 42!", splitR50k, []string{"it", "'s", " 42", "!"}},
		{"a    b", splitR50k, []string{"a", "   ", " b"}},
		{"12345", splitR50k, []string{"12345"}},
		{"12345", splitCl100k, []string{"123", "45"}},
		{"DON'T", splitCl100k, []string{"DON", "'T"}},
		{"DON'T", splitR50k, []string{"DON", "'", "T"}},
		{"today\n \n", splitCl100k, []string{"today", "\n \n"}},
	}
	for _, c := range cases {
		if got := c.split(c.text); !slices.Equal(got, c.want) {
			t.Errorf("split %q: got %q, expected %q", c.text, got, c.want)
		}
	}
}

func TestCutsACharacter(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("f\xc3"), 256)
	v.Add([]byte("\xc3\xa9"), 257)
	v.Add([]byte("ca"), 258)
	if !cutsACharacter([]int{258, 256, 0xa9}, v) {
		t.Error("ca, f\\xc3, \\xa9 cuts é in two")
	}
	if cutsACharacter([]int{258, 'f', 257}, v) {
		t.Error("ca, f, é cuts no character")
	}
}

func TestMergeFromCharacters(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("f\xc3"), 256)
	v.Add([]byte("\xc3\xa9"), 257)
	v.Add([]byte("ca"), 258)
	if got := bytePairMerge([]byte("café"), v); len(got) != 3 || string(got[1]) != "f\xc3" {
		t.Errorf("bytes merge into %q", got)
	}
	if got := mergeFromCharacters("café", v); !slices.Equal(got, []int{258, 'f', 257}) {
		t.Errorf("mergeFromCharacters(café) = %v", got)
	}
	// é's bytes aren't a token here, so a program that starts from characters has no id for it.
	if got := mergeFromCharacters("café", byteValueVocabulary()); got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestSpecialTokenMistakes(t *testing.T) {
	v := cl100kBaseVocabulary()
	if got := encodeWithoutTail("<|endoftext|> ", v); !slices.Equal(got, []int{100257}) {
		t.Errorf("encodeWithoutTail = %v", got)
	}
	if got := encodeWithoutTail("hello <|endoftext|>", v); got != nil {
		t.Errorf("expected nil when nothing follows the last special token, got %v", got)
	}
	if got := collapseRepeatedSpecialTokens("a<|endoftext|><|endoftext|><|endoftext|>b<|fim_prefix|>"); got != "a<|endoftext|>b<|fim_prefix|>" {
		t.Errorf("collapseRepeatedSpecialTokens = %q", got)
	}
	if got := encodeAllowingSpecial("<|endoftext|><|endoftext|>", v, splitCl100k, cl100kSpecialTokens); !slices.Equal(got, []int{100257, 100257}) {
		t.Errorf("encodeAllowingSpecial = %v", got)
	}
	if got := encodeAllowingSpecial("<|endoftext|> ", v, splitCl100k, cl100kSpecialTokens); !slices.Equal(got, []int{100257, 220}) {
		t.Errorf("encodeAllowingSpecial = %v", got)
	}
}

func TestShuffledRanksFileReadsBack(t *testing.T) {
	v := byteValueVocabulary()
	v.Add([]byte("ab"), 256)
	lines := v.TiktokenLines()
	if len(lines) != 257 || lines[0] != "AA== 0" || lines[256] != "YWI= 256" {
		t.Errorf("unexpected lines %q ... %q", lines[0], lines[len(lines)-1])
	}
	parsed, err := ParseTiktokenFile([]byte(strings.Join(random.ShuffleArray(lines), "\n")))
	if err != nil || parsed.MustRank([]byte("ab")) != 256 || parsed.MustRank([]byte{0}) != 0 {
		t.Errorf("a shuffled file doesn't read back: %v", err)
	}
}
