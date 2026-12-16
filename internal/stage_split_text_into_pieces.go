package internal

import (
	"fmt"
	"slices"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

var contractions = []string{"'s", "'t", "'re", "'ve", "'m", "'ll", "'d"}

// Words of letters only, some of them not ASCII.
var letterWords = []string{"café", "naïve", "über", "señor", "crème", "привет", "мир", "γειά", "日本"}

// Split text into pieces
func testSplitTextIntoPieces(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	logger := harness.Logger

	// A token that spans a word boundary, ranked before the words' own merges.
	words := randomDistinctWords(2)
	boundaryText := words[0] + " " + words[1]
	boundaryVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		last, first := words[0][len(words[0])-1:], words[1][:1]
		b.merge(last, " ")
		b.merge(last+" ", first)
		b.learn(words[0], 1)
		b.learn(" "+words[1], 1)
		return b.vocabulary, struct{}{}
	}, acceptSplitCase(boundaryText, noSplit))

	// A contraction, a number and punctuation, with tokens that span the boundaries between them.
	contractionWords := randomDistinctWords(1)
	contractionText := fmt.Sprintf("%s%s %s%s", contractionWords[0], random.RandomElementFromArray(contractions), randomDigits(random.RandomInt(2, 4)), random.RandomElementFromArray(punctuation))
	contractionVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		pieces := splitR50k(contractionText)
		mergeAcrossBoundaries(b, pieces)
		for _, piece := range pieces {
			b.learn(piece, 1)
		}
		return b.vocabulary, struct{}{}
	}, acceptSplitCase(contractionText, noSplit, splitOnSpaces))

	// A run of spaces before a word: the last space starts the word's piece.
	spaceWords := randomDistinctWords(2)
	spaces := random.RandomInt(3, 6)
	spacesText := spaceWords[0] + strings.Repeat(" ", spaces) + spaceWords[1]
	spacesVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		b.learn(strings.Repeat(" ", spaces), 1)
		b.learn(spaceWords[0], 1)
		b.learn(" "+spaceWords[1], 1)
		return b.vocabulary, struct{}{}
	}, acceptSplitCase(spacesText, noSplit, splitOnSpaces))

	// Everything GPT-2's pattern tells apart, in random text.
	sentence := randomGPT2Sentence()
	sentenceVocabulary, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		pieces := splitR50k(sentence)
		mergeAcrossBoundaries(b, pieces)
		for _, piece := range pieces {
			b.learn(piece, random.RandomInt(1, 3))
		}
		return b.vocabulary, struct{}{}
	}, acceptSplitCase(sentence, noSplit, splitOnSpaces, splitCl100k))

	// A number that ends in a character that's a number but not an ASCII digit, such as ².
	digitWords := randomDistinctWords(2)
	digitText := fmt.Sprintf("%s %s%s %s", digitWords[0], randomDigits(random.RandomInt(1, 3)), random.RandomElementFromArray(nonASCIINumbers), digitWords[1])
	digitVocabulary := mistakeVocabulary(digitText, splitR50kASCIIDigits)

	// Punctuation after a space: the space starts the punctuation's piece.
	punctuationWords := randomDistinctWords(2)
	punctuationText := fmt.Sprintf("%s %s %s", punctuationWords[0], random.RandomElementFromArray(punctuation), punctuationWords[1])
	punctuationVocabulary := mistakeVocabulary(punctuationText, splitR50kNoSpaceBeforePunctuation)

	// A contraction in capitals, which GPT-2's pattern doesn't take as a contraction.
	capitalWords := randomDistinctWords(2)
	capitalText := fmt.Sprintf("%s%s %s", strings.ToUpper(capitalWords[0]), strings.ToUpper(random.RandomElementFromArray(contractions)), capitalWords[1])
	capitalVocabulary := mistakeVocabulary(capitalText, splitR50kIgnoreCase)

	// What a pattern whose whitespace alternative takes the whole run of spaces gives.
	wholeRun := []wrongAnswer{{
		Tokens: slices.Concat(encodePiece([]byte(spaceWords[0]), spacesVocabulary), encodePiece([]byte(strings.Repeat(" ", spaces)), spacesVocabulary), encodePiece([]byte(spaceWords[1]), spacesVocabulary)),
		Hint:   "Your program kept the whole run of spaces as one piece. The last space before a word starts the word's piece, as GPT-2's pattern has \\s+(?!\\S) before \\s.",
	}}

	cases := []struct {
		name       string
		text       string
		vocabulary *Vocabulary
		wrong      []wrongAnswer
	}{
		{"no token crosses a word boundary", boundaryText, boundaryVocabulary, nil},
		{"contractions, numbers and punctuation are pieces of their own", contractionText, contractionVocabulary, nil},
		{"the last space of a run starts the next word's piece", spacesText, spacesVocabulary, wholeRun},
		{"numbers include digits that aren't ASCII", digitText, digitVocabulary, nil},
		{"a space joins the punctuation after it", punctuationText, punctuationVocabulary, nil},
		{"contractions are lowercase only", capitalText, capitalVocabulary, nil},
		{"text with every kind of piece", sentence, sentenceVocabulary, nil},
	}
	for _, c := range cases {
		path, err := program.writeRanksFile(c.vocabulary)
		if err != nil {
			return err
		}
		logger.Infof("GPT-2's pattern splits the text into %s", formatPieces(splitR50k(c.text)))
		if err := runTestCase(program, logger, splitCase(c.name, c.text, path, c.vocabulary, c.wrong...)); err != nil {
			return err
		}
	}
	return nil
}

// Characters that are numbers, \p{N}, but not ASCII digits. Each was in Unicode 9 or earlier.
var nonASCIINumbers = []string{"²", "³", "¹", "½", "¼", "¾", "٣", "٧"}

// mistakeVocabulary makes a vocabulary for text where splitting it the wrong way gives other tokens than
// GPT-2's pattern. It ranks tokens across the boundaries of both ways of splitting first, so only a program that
// splits where GPT-2's pattern does gets its tokens.
func mistakeVocabulary(text string, wrong Splitter) *Vocabulary {
	v, _ := generate(func() (*Vocabulary, struct{}) {
		b := newVocabularyBuilder()
		pieces := splitR50k(text)
		mergeAcrossBoundaries(b, wrong(text))
		mergeAcrossBoundaries(b, pieces)
		for _, piece := range pieces {
			b.learn(piece, random.RandomInt(1, 3))
		}
		return b.vocabulary, struct{}{}
	}, acceptSplitCase(text, wrong))
	return v
}

// mergeAcrossBoundaries ranks a token for each pair of pieces, joining the last byte of one and the first byte
// of the next, before any other merge. A program that doesn't split where the pattern does will merge them.
func mergeAcrossBoundaries(b *vocabularyBuilder, pieces []string) {
	for i := 0; i+1 < len(pieces); i++ {
		left, right := pieces[i], pieces[i+1]
		b.merge(left[len(left)-1:], right[:1])
	}
}

// acceptSplitCase takes a vocabulary when each of the wrong ways to split the text gives other tokens than
// GPT-2's pattern.
func acceptSplitCase(text string, wrongSplits ...Splitter) func(*Vocabulary, struct{}) bool {
	return func(v *Vocabulary, _ struct{}) bool {
		expected := encodeOrdinary(text, v, splitR50k)
		for _, split := range wrongSplits {
			if slices.Equal(expected, encodeOrdinary(text, v, split)) {
				return false
			}
		}
		return true
	}
}

// splitCase encodes text with GPT-2's pattern. The wrong answers given come before the general ones.
func splitCase(name, text, path string, v *Vocabulary, wrong ...wrongAnswer) EncodeTestCase {
	return EncodeTestCase{
		Name:       name,
		Options:    tokenizerOptions{RanksPath: path},
		Text:       text,
		Expected:   encodeOrdinary(text, v, splitR50k),
		Vocabulary: v,
		WrongAnswers: append(wrong,
			wrongAnswer{Tokens: encodeOrdinary(text, v, noSplit), Hint: "This is what merging the whole text as one piece gives. Split it into pieces with GPT-2's pattern first, and merge each piece on its own."},
			wrongAnswer{Tokens: encodeOrdinary(text, v, splitOnSpaces), Hint: "This is what splitting the text only at spaces gives. Split it with GPT-2's pattern, which also splits off contractions, numbers, punctuation and runs of spaces."},
			wrongAnswer{Tokens: encodeOrdinary(text, v, splitR50kASCIIDigits), Hint: "This is what a pattern that only takes ASCII digits as numbers gives. \\p{N} matches every character that's a number, such as ² and ½."},
			wrongAnswer{Tokens: encodeOrdinary(text, v, splitR50kNoSpaceBeforePunctuation), Hint: "This is what a pattern without the space before punctuation gives. GPT-2's pattern has ` ?[^\\s\\p{L}\\p{N}]++`, so a space joins the punctuation after it."},
			wrongAnswer{Tokens: encodeOrdinary(text, v, splitR50kIgnoreCase), Hint: "This is what matching contractions in any case gives. GPT-2's pattern only matches them in lowercase, so 'S is two pieces, ' and S."},
			wrongAnswer{Tokens: encodeOrdinary(text, v, splitCl100k), Hint: "This is what cl100k_base's pattern gives. Without --encoding, split with GPT-2's pattern."},
		),
	}
}

// randomGPT2Sentence has words with capitals and letters that aren't ASCII, a contraction, a long number,
// punctuation, a newline, a run of spaces and trailing spaces.
func randomGPT2Sentence() string {
	words := randomDistinctWords(4)
	return fmt.Sprintf("%s%s %s %s%s\n%s  %s %s ",
		capitalized(words[0]), random.RandomElementFromArray(contractions), random.RandomElementFromArray(letterWords),
		randomDigits(random.RandomInt(5, 8)), random.RandomElementFromArray(punctuation), words[1], words[2],
		random.RandomElementFromArray(letterWords))
}

func formatPieces(pieces []string) string {
	quoted := make([]string, len(pieces))
	for i, piece := range pieces {
		quoted[i] = fmt.Sprintf("%q", piece)
	}
	return strings.Join(quoted, ", ")
}
