package internal

import (
	"github.com/codecrafters-io/tester-utils/random"
)

// vocabularyBuilder makes vocabularies the way BPE training does: the 256 single bytes, then tokens that each
// join two tokens already in it, ranked in the order they're added.
type vocabularyBuilder struct {
	vocabulary *Vocabulary
	nextRank   int
}

// newVocabularyBuilder ranks the single bytes in a random order, as cl100k_base.tiktoken doesn't rank a byte
// by its value either.
func newVocabularyBuilder() *vocabularyBuilder {
	order := make([]int, 256)
	for i := range order {
		order[i] = i
	}
	order = random.ShuffleArray(order)
	v := NewVocabulary()
	for rank, b := range order {
		v.Add([]byte{byte(b)}, rank)
	}
	return &vocabularyBuilder{vocabulary: v, nextRank: 256}
}

// merge adds the token that joins left and right, unless it's there already.
func (b *vocabularyBuilder) merge(left, right string) {
	b.vocabulary.MustRank([]byte(left))
	b.vocabulary.MustRank([]byte(right))
	token := []byte(left + right)
	if _, ok := b.vocabulary.Rank(token); ok {
		return
	}
	b.vocabulary.Add(token, b.nextRank)
	b.nextRank++
}

// learn adds merges, each of a random adjacent pair of the parts text merges into, until it merges into at most
// the given number of parts. Each new merge outranks every earlier one, so the parts only ever get fewer.
func (b *vocabularyBuilder) learn(text string, parts int) {
	for {
		current := bytePairMerge([]byte(text), b.vocabulary)
		if len(current) <= parts {
			return
		}
		i := random.RandomInt(0, len(current)-1)
		b.merge(string(current[i]), string(current[i+1]))
	}
}

// isConsistent is whether every token is what merging its own bytes gives, as in a trained vocabulary. Then
// tiktoken's shortcut for a piece that's itself a token gives the same answer as merging, so a learner who
// merges as the stages describe gets tiktoken's answer.
func isConsistent(v *Vocabulary) bool {
	for _, rank := range v.Ranks() {
		token, _ := v.Token(rank)
		if len(token) > 1 && len(bytePairMerge(token, v)) != 1 {
			return false
		}
	}
	return true
}

// generate calls build until it returns a vocabulary that's consistent and that accept takes, and returns what
// build returned with it.
func generate[T any](build func() (*Vocabulary, T), accept func(*Vocabulary, T) bool) (*Vocabulary, T) {
	for attempt := 0; attempt < 2000; attempt++ {
		v, extra := build()
		if isConsistent(v) && accept(v, extra) {
			return v, extra
		}
	}
	panic("couldn't generate a vocabulary for this test case")
}
