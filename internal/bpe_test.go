package internal

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// tiktokenAnswers are tiktoken's own answers, recorded by scripts/record_tiktoken_answers.py.
type tiktokenAnswers struct {
	Splits []struct {
		Text     string              `json:"text"`
		R50k     []string            `json:"r50k"`
		Cl100k   []string            `json:"cl100k"`
		Variants map[string][]string `json:"variants"`
	} `json:"splits"`
	Cl100k []struct {
		Text   string `json:"text"`
		Tokens []int  `json:"tokens"`
	} `json:"cl100k"`
	Special []struct {
		Text   string `json:"text"`
		Tokens []int  `json:"tokens"`
	} `json:"special"`
	Merges []struct {
		Vocabulary map[string]int `json:"vocabulary"`
		ByteRanks  []int          `json:"byte_ranks"`
		Word       string         `json:"word"`
		Tokens     []int          `json:"tokens"`
	} `json:"merges"`
	LossyUTF8 []struct {
		Bytes string `json:"bytes"`
		Text  string `json:"text"`
	} `json:"lossy_utf8"`
}

func loadTiktokenAnswers(t *testing.T) tiktokenAnswers {
	t.Helper()
	contents, err := os.ReadFile("testdata/tiktoken_answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var answers tiktokenAnswers
	if err := json.Unmarshal(contents, &answers); err != nil {
		t.Fatal(err)
	}
	return answers
}

func TestSplittersMatchTiktokenPatterns(t *testing.T) {
	answers := loadTiktokenAnswers(t)
	if len(answers.Splits) < 1000 {
		t.Fatalf("expected recorded splits, got %d", len(answers.Splits))
	}
	for _, answer := range answers.Splits {
		if got := splitR50k(answer.Text); !slices.Equal(got, answer.R50k) {
			t.Fatalf("r50k_base split of %q: expected %q, got %q", answer.Text, answer.R50k, got)
		}
		if got := splitCl100k(answer.Text); !slices.Equal(got, answer.Cl100k) {
			t.Fatalf("cl100k_base split of %q: expected %q, got %q", answer.Text, answer.Cl100k, got)
		}
	}
}

// The patterns with a mistake in them give the same pieces as Python's regex does with the same mistake, so a
// case that tells one apart from the real pattern catches the mistake.
func TestMistakenSplittersMatchPython(t *testing.T) {
	answers := loadTiktokenAnswers(t)
	splitters := map[string]Splitter{
		"r50k_ascii_digits":                splitR50kASCIIDigits,
		"r50k_no_space_before_punctuation": splitR50kNoSpaceBeforePunctuation,
		"r50k_ignore_case":                 splitR50kIgnoreCase,
		"cl100k_ascii_digits":              splitCl100kASCIIDigits,
		"cl100k_match_case":                splitCl100kMatchCase,
	}
	for name, split := range splitters {
		differs := 0
		for _, answer := range answers.Splits {
			expected, ok := answer.Variants[name]
			if !ok {
				t.Fatalf("no recorded split for %s", name)
			}
			if got := split(answer.Text); !slices.Equal(got, expected) {
				t.Fatalf("%s split of %q: expected %q, got %q", name, answer.Text, expected, got)
			}
			real := answer.R50k
			if name[:4] == "cl10" {
				real = answer.Cl100k
			}
			if !slices.Equal(expected, real) {
				differs++
			}
		}
		if differs == 0 {
			t.Errorf("%s never splits differently from the real pattern", name)
		}
	}
}

func TestBytePairMergeMatchesTiktoken(t *testing.T) {
	answers := loadTiktokenAnswers(t)
	if len(answers.Merges) < 100 {
		t.Fatalf("expected recorded merges, got %d", len(answers.Merges))
	}
	for _, answer := range answers.Merges {
		v := NewVocabulary()
		for b, rank := range answer.ByteRanks {
			v.Add([]byte{byte(b)}, rank)
		}
		for token, rank := range answer.Vocabulary {
			decoded, _ := hex.DecodeString(token)
			v.Add(decoded, rank)
		}
		if got := encodePiece([]byte(answer.Word), v); !slices.Equal(got, answer.Tokens) {
			t.Fatalf("%q with %v: expected %v, got %v", answer.Word, answer.Vocabulary, answer.Tokens, got)
		}
	}
}

func TestCl100kEncodingMatchesTiktoken(t *testing.T) {
	answers := loadTiktokenAnswers(t)
	v := cl100kBaseVocabulary()
	if v.Size() != 100256 {
		t.Fatalf("expected 100256 tokens in cl100k_base, got %d", v.Size())
	}
	for _, answer := range answers.Cl100k {
		if got := encodeOrdinary(answer.Text, v, splitCl100k); !slices.Equal(got, answer.Tokens) {
			t.Fatalf("%q: expected %v, got %v", answer.Text, answer.Tokens, got)
		}
	}
	for _, answer := range answers.Special {
		if got := encodeAllowingSpecial(answer.Text, v, splitCl100k, cl100kSpecialTokens); !slices.Equal(got, answer.Tokens) {
			t.Fatalf("%q: expected %v, got %v", answer.Text, answer.Tokens, got)
		}
		if got := string(decodeTokens(answer.Tokens, v, cl100kSpecialTokens)); got != answer.Text {
			t.Fatalf("decoding %v: expected %q, got %q", answer.Tokens, answer.Text, got)
		}
	}
}

// The design's examples, from tiktoken's tests.
func TestCl100kKnownAnswers(t *testing.T) {
	v := cl100kBaseVocabulary()
	cases := []struct {
		text   string
		tokens []int
	}{
		{"hello world", []int{15339, 1917}},
		{"today\n \n", []int{31213, 27907}},
		{"hello world!!!? (안녕하세요!) lol123 😉", []int{15339, 1917, 12340, 30, 320, 31495, 230, 75265, 243, 92245, 16715, 28509, 4513, 57037}},
	}
	for _, c := range cases {
		if got := encodeOrdinary(c.text, v, splitCl100k); !slices.Equal(got, c.tokens) {
			t.Errorf("%q: expected %v, got %v", c.text, c.tokens, got)
		}
	}
	if got := encodeAllowingSpecial("hello <|endoftext|>", v, splitCl100k, cl100kSpecialTokens); !slices.Equal(got, []int{15339, 220, 100257}) {
		t.Errorf("expected [15339 220 100257], got %v", got)
	}
}

func TestLossyUTF8MatchesPython(t *testing.T) {
	answers := loadTiktokenAnswers(t)
	for _, answer := range answers.LossyUTF8 {
		data, _ := hex.DecodeString(answer.Bytes)
		if got := lossyUTF8(data); got != answer.Text {
			t.Fatalf("% x: expected %q, got %q", data, answer.Text, got)
		}
	}
	if got := lossyUTF8([]byte{104, 195}); got != "h�" {
		t.Errorf("expected %q, got %q", "h�", got)
	}

	// xq7's case with two cut-off characters in a row takes its expected text from this recorded Python answer.
	found := false
	for _, answer := range answers.LossyUTF8 {
		if answer.Bytes == hex.EncodeToString(twoCutOffCharacters) {
			found = true
			if got := lossyUTF8(twoCutOffCharacters); got != answer.Text || got != "h\uFFFD\uFFFDi" {
				t.Errorf("% x: expected %q, got %q", twoCutOffCharacters, answer.Text, got)
			}
		}
	}
	if !found {
		t.Errorf("no recorded Python answer for % x; run scripts/record_tiktoken_answers.py", twoCutOffCharacters)
	}
}

func TestTiktokenFileRoundTrips(t *testing.T) {
	v := NewVocabulary()
	v.Add([]byte("ll"), 300)
	v.Add([]byte{0xC3}, 0)
	v.Add([]byte(" hello"), 7)
	contents := string(v.TiktokenFile())
	if contents != "ww== 0\nIGhlbGxv 7\nbGw= 300\n" {
		t.Fatalf("unexpected file: %q", contents)
	}
	parsed, err := ParseTiktokenFile([]byte(contents))
	if err != nil {
		t.Fatal(err)
	}
	if rank, _ := parsed.Rank([]byte(" hello")); rank != 7 || parsed.Size() != 3 {
		t.Fatalf("unexpected vocabulary: %v", parsed.ranks)
	}
}
