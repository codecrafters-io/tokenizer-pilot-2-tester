package internal

import (
	"regexp"
)

// Encoders a learner could plausibly write instead of tiktoken's. A case is only worth running when its
// expected tokens differ from theirs, and when a program's output matches one of them, the failure says which
// mistake it is.

// mergeLeftToRight merges the leftmost adjacent pair whose joined bytes are in the vocabulary, whatever its rank.
func mergeLeftToRight(piece []byte, v *Vocabulary) []int {
	parts := splitBytes(piece)
	for {
		merged := false
		for i := 0; i+1 < len(parts); i++ {
			if _, ok := v.Rank(joined(parts[i], parts[i+1])); ok {
				parts[i] = joined(parts[i], parts[i+1])
				parts = append(parts[:i+1], parts[i+2:]...)
				merged = true
				break
			}
		}
		if !merged {
			return ranksOf(parts, v)
		}
	}
}

// longestMatch takes the longest token the rest of the piece starts with, again and again.
func longestMatch(piece []byte, v *Vocabulary) []int {
	tokens := []int{}
	for len(piece) > 0 {
		for end := len(piece); end > 0; end-- {
			if rank, ok := v.Rank(piece[:end]); ok {
				tokens = append(tokens, rank)
				piece = piece[end:]
				break
			}
		}
	}
	return tokens
}

// mergeFromCharacters merges by lowest rank like bytePairMerge, but starts from whole characters instead of
// single bytes. It's nil when it ends with a part that isn't a token, where such a program would fail.
func mergeFromCharacters(text string, v *Vocabulary) []int {
	parts := [][]byte{}
	for _, r := range text {
		parts = append(parts, []byte(string(r)))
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
	tokens := make([]int, len(parts))
	for i, part := range parts {
		rank, ok := v.Rank(part)
		if !ok {
			return nil
		}
		tokens[i] = rank
	}
	return tokens
}

// mergeRightmostOnTie merges by lowest rank like bytePairMerge, but picks the rightmost pair on a tie.
func mergeRightmostOnTie(piece []byte, v *Vocabulary) []int {
	parts := splitBytes(piece)
	for len(parts) > 1 {
		best, bestRank := -1, 0
		for i := 0; i+1 < len(parts); i++ {
			rank, ok := v.Rank(joined(parts[i], parts[i+1]))
			if ok && (best == -1 || rank <= bestRank) {
				best, bestRank = i, rank
			}
		}
		if best == -1 {
			break
		}
		parts[best] = joined(parts[best], parts[best+1])
		parts = append(parts[:best+1], parts[best+2:]...)
	}
	return ranksOf(parts, v)
}

func splitBytes(piece []byte) [][]byte {
	parts := make([][]byte, len(piece))
	for i := range piece {
		parts[i] = piece[i : i+1]
	}
	return parts
}

// noSplit treats the whole text as one piece.
func noSplit(text string) []string {
	if text == "" {
		return []string{}
	}
	return []string{text}
}

var spaceSeparated = regexp.MustCompile(` ?\S+|\s+`)

// splitOnSpaces keeps each word with the space before it, without GPT-2's pattern.
func splitOnSpaces(text string) []string {
	return spaceSeparated.FindAllString(text, -1)
}

// perTokenText decodes each token to text on its own, then joins the texts.
func perTokenText(tokens []int, v *Vocabulary) string {
	out := ""
	for _, token := range tokens {
		out += lossyUTF8(decodeTokens([]int{token}, v, nil))
	}
	return out
}
