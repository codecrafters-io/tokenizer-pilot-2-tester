package internal

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Vocabulary maps each token's bytes to its rank, as a .tiktoken ranks file does. A token's id is its rank.
type Vocabulary struct {
	ranks  map[string]int
	tokens map[int][]byte
}

func NewVocabulary() *Vocabulary {
	return &Vocabulary{ranks: map[string]int{}, tokens: map[int][]byte{}}
}

// byteValueVocabulary is the vocabulary stages 1 and 2 use: the 256 single bytes, each ranked by its value.
func byteValueVocabulary() *Vocabulary {
	v := NewVocabulary()
	for b := 0; b < 256; b++ {
		v.Add([]byte{byte(b)}, b)
	}
	return v
}

func (v *Vocabulary) Add(token []byte, rank int) {
	if _, ok := v.ranks[string(token)]; ok {
		panic(fmt.Sprintf("token %q is already in the vocabulary", token))
	}
	if _, ok := v.tokens[rank]; ok {
		panic(fmt.Sprintf("rank %d is already in the vocabulary", rank))
	}
	v.ranks[string(token)] = rank
	v.tokens[rank] = append([]byte{}, token...)
}

func (v *Vocabulary) Rank(token []byte) (int, bool) {
	rank, ok := v.ranks[string(token)]
	return rank, ok
}

func (v *Vocabulary) MustRank(token []byte) int {
	rank, ok := v.Rank(token)
	if !ok {
		panic(fmt.Sprintf("token %q isn't in the vocabulary", token))
	}
	return rank
}

func (v *Vocabulary) Token(rank int) ([]byte, bool) {
	token, ok := v.tokens[rank]
	return token, ok
}

func (v *Vocabulary) Size() int {
	return len(v.ranks)
}

// Ranks lists every rank in increasing order.
func (v *Vocabulary) Ranks() []int {
	ranks := make([]int, 0, len(v.tokens))
	for rank := range v.tokens {
		ranks = append(ranks, rank)
	}
	sort.Ints(ranks)
	return ranks
}

// TiktokenLines is the vocabulary as the lines of a .tiktoken file: each token's bytes in base64, a space and
// its rank, in rank order.
func (v *Vocabulary) TiktokenLines() []string {
	lines := make([]string, 0, len(v.tokens))
	for _, rank := range v.Ranks() {
		lines = append(lines, fmt.Sprintf("%s %d", base64.StdEncoding.EncodeToString(v.tokens[rank]), rank))
	}
	return lines
}

// TiktokenFile is the vocabulary in tiktoken's .tiktoken format, in rank order as tiktoken's own files are.
func (v *Vocabulary) TiktokenFile() []byte {
	var out bytes.Buffer
	for _, line := range v.TiktokenLines() {
		out.WriteString(line + "\n")
	}
	return out.Bytes()
}

// ParseTiktokenFile reads a vocabulary in tiktoken's .tiktoken format, as tiktoken's load_tiktoken_bpe does.
func ParseTiktokenFile(contents []byte) (*Vocabulary, error) {
	v := NewVocabulary()
	for i, line := range strings.Split(string(contents), "\n") {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("line %d: expected a token and a rank, got %q", i+1, line)
		}
		token, err := base64.StdEncoding.DecodeString(fields[0])
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", i+1, err)
		}
		rank, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", i+1, err)
		}
		v.Add(token, rank)
	}
	return v, nil
}

// describeToken shows a token's bytes for a failure message, such as 1080 ("ll").
func (v *Vocabulary) describeToken(rank int, specialTokens map[string]int) string {
	for text, id := range specialTokens {
		if id == rank {
			return fmt.Sprintf("%d (%q)", rank, text)
		}
	}
	if token, ok := v.Token(rank); ok {
		return fmt.Sprintf("%d (%q)", rank, token)
	}
	return fmt.Sprintf("%d (not in the vocabulary)", rank)
}
