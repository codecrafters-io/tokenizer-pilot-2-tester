package internal

import (
	"strings"
)

// This file is a port of tiktoken's encoder (src/lib.rs), used to work out the expected tokens.

// bytePairMerge is tiktoken's _byte_pair_merge. It starts from single bytes and merges the adjacent pair whose
// joined bytes have the lowest rank, the leftmost pair on a tie, until no joined pair is in the vocabulary. It
// returns the parts the piece ends up in.
func bytePairMerge(piece []byte, v *Vocabulary) [][]byte {
	parts := make([][]byte, len(piece))
	for i := range piece {
		parts[i] = piece[i : i+1]
	}
	for len(parts) > 1 {
		best, bestRank := -1, 0
		for i := 0; i+1 < len(parts); i++ {
			rank, ok := v.Rank(joined(parts[i], parts[i+1]))
			if ok && (best == -1 || rank < bestRank) {
				best, bestRank = i, rank
			}
		}
		if best == -1 {
			break
		}
		parts[best] = joined(parts[best], parts[best+1])
		parts = append(parts[:best+1], parts[best+2:]...)
	}
	return parts
}

func joined(a, b []byte) []byte {
	out := make([]byte, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}

func ranksOf(parts [][]byte, v *Vocabulary) []int {
	ranks := make([]int, len(parts))
	for i, part := range parts {
		ranks[i] = v.MustRank(part)
	}
	return ranks
}

// encodePiece encodes one piece as tiktoken does: a piece that's itself a token is that token, and any other
// piece goes through bytePairMerge.
func encodePiece(piece []byte, v *Vocabulary) []int {
	if rank, ok := v.Rank(piece); ok {
		return []int{rank}
	}
	return ranksOf(bytePairMerge(piece, v), v)
}

// Splitter cuts text into pieces, as an encoding's pattern does.
type Splitter func(text string) []string

// encodeOrdinary is tiktoken's encode_ordinary: split, then encode each piece on its own.
func encodeOrdinary(text string, v *Vocabulary, split Splitter) []int {
	tokens := []int{}
	for _, piece := range split(text) {
		tokens = append(tokens, encodePiece([]byte(piece), v)...)
	}
	return tokens
}

// encodeAllowingSpecial is tiktoken's encode with allowed_special="all": each special token in the text becomes
// its id, and the text between them is encoded as ordinary text.
func encodeAllowingSpecial(text string, v *Vocabulary, split Splitter, specialTokens map[string]int) []int {
	tokens := []int{}
	for {
		at, special := findSpecialToken(text, specialTokens)
		if at == -1 {
			return append(tokens, encodeOrdinary(text, v, split)...)
		}
		tokens = append(tokens, encodeOrdinary(text[:at], v, split)...)
		tokens = append(tokens, specialTokens[special])
		text = text[at+len(special):]
	}
}

// findSpecialToken finds the first special token in text, or -1. No special token starts another, so two can't
// match at the same place.
func findSpecialToken(text string, specialTokens map[string]int) (int, string) {
	at, found := -1, ""
	for special := range specialTokens {
		i := strings.Index(text, special)
		if i != -1 && (at == -1 || i < at) {
			at, found = i, special
		}
	}
	return at, found
}

// decodeTokens joins the tokens' bytes, as tiktoken's decode_bytes does.
func decodeTokens(ids []int, v *Vocabulary, specialTokens map[string]int) []byte {
	out := []byte{}
	for _, id := range ids {
		if token, ok := v.Token(id); ok {
			out = append(out, token...)
			continue
		}
		for special, specialID := range specialTokens {
			if specialID == id {
				out = append(out, special...)
			}
		}
	}
	return out
}

// lossyUTF8 decodes bytes as tiktoken's decode(errors="replace") does: each maximal invalid subpart becomes one
// U+FFFD, as in Python and Rust's from_utf8_lossy.
func lossyUTF8(b []byte) string {
	var out strings.Builder
	for i := 0; i < len(b); {
		n := validSequenceLength(b[i:])
		if n > 0 {
			out.Write(b[i : i+n])
			i += n
			continue
		}
		out.WriteRune('�')
		i += maximalSubpartLength(b[i:])
	}
	return out.String()
}

// validSequenceLength is the length of the well-formed UTF-8 character b starts with, or 0.
func validSequenceLength(b []byte) int {
	need, lo, hi := sequenceShape(b[0])
	if need == 0 {
		return 0
	}
	if len(b) < need {
		return 0
	}
	for k := 1; k < need; k++ {
		l, h := byte(0x80), byte(0xBF)
		if k == 1 {
			l, h = lo, hi
		}
		if b[k] < l || b[k] > h {
			return 0
		}
	}
	return need
}

// maximalSubpartLength is how many bytes of an ill-formed sequence one U+FFFD replaces: the longest prefix that
// could still start a well-formed character, or 1 (Unicode's "maximal subpart" rule).
func maximalSubpartLength(b []byte) int {
	need, lo, hi := sequenceShape(b[0])
	if need == 0 {
		return 1
	}
	n := 1
	for k := 1; k < need && k < len(b); k++ {
		l, h := byte(0x80), byte(0xBF)
		if k == 1 {
			l, h = lo, hi
		}
		if b[k] < l || b[k] > h {
			break
		}
		n++
	}
	return n
}

// sequenceShape gives the length of the character a lead byte starts, and the range its second byte must be
// in (RFC 3629's table), or 0 for a byte that can't start one.
func sequenceShape(lead byte) (int, byte, byte) {
	switch {
	case lead < 0x80:
		return 1, 0, 0
	case lead >= 0xC2 && lead <= 0xDF:
		return 2, 0x80, 0xBF
	case lead == 0xE0:
		return 3, 0xA0, 0xBF
	case lead >= 0xE1 && lead <= 0xEC, lead == 0xEE, lead == 0xEF:
		return 3, 0x80, 0xBF
	case lead == 0xED:
		return 3, 0x80, 0x9F
	case lead == 0xF0:
		return 4, 0x90, 0xBF
	case lead >= 0xF1 && lead <= 0xF3:
		return 4, 0x80, 0xBF
	case lead == 0xF4:
		return 4, 0x80, 0x8F
	}
	return 0, 0, 0
}
