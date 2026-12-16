package internal

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

// Characters that take three bytes in UTF-8.
var threeByteWords = []string{"日本", "東京", "世界", "안녕", "中文"}

// Two cut-off characters next to each other: 195 starts a two-byte character and 230 151 starts a three-byte one.
// Python's bytes.decode("utf-8", errors="replace") gives "h", U+FFFD, U+FFFD, "i", and the unit tests check
// lossyUTF8 against that recorded answer.
var twoCutOffCharacters = []byte{104, 195, 230, 151, 105}

// Encode and decode UTF-8
func testEncodeAndDecodeUTF8(harness *test_case_harness.TestCaseHarness) error {
	program := newTokenizerProgram(harness)
	v := byteValueVocabulary()

	mixed := fmt.Sprintf("%s %s %s", randomLowercaseWord(), random.RandomElementFromArray(threeByteWords), random.RandomElementFromArray(emoji))
	decoded := fmt.Sprintf("%s %s", random.RandomElementFromArray(multiByteWords), randomLowercaseWord())

	// A word, the first two bytes of a three-byte character, then more text.
	words := randomDistinctWords(2)
	cut := []byte(random.RandomElementFromArray(threeByteWords))[:2]
	truncated := append(append([]byte(words[0]), cut...), []byte(" "+words[1])...)

	// A four-byte character after a word.
	fourByteWord, fourByte := randomLowercaseWord(), random.RandomElementFromArray(emoji)
	fourByteText := fourByteWord + " " + fourByte
	// Byte 255 is never part of UTF-8, between two words.
	ffWords := randomDistinctWords(2)
	ffBytes := append(append([]byte(ffWords[0]), 255), []byte(ffWords[1])...)
	// Spaces at both ends of the text.
	padded := strings.Repeat(" ", random.RandomInt(1, 3)) + randomLowercaseWord() + strings.Repeat(" ", random.RandomInt(1, 3))

	latin1 := func(b []byte) string {
		var out strings.Builder
		for _, c := range b {
			out.WriteRune(rune(c))
		}
		return out.String()
	}
	latin1Hint := "Your program turned each byte into a character of its own. Join the bytes, then decode them as UTF-8."

	return runTestCases(program, harness.Logger, []testCase{
		EncodeTestCase{
			Name:         "é takes two bytes",
			Text:         "héllo",
			Expected:     byteValues("héllo"),
			Vocabulary:   v,
			WrongAnswers: []wrongAnswer{{Tokens: codePoints("héllo"), Hint: "Your program printed code points. Print the bytes of the text's UTF-8 encoding."}},
		},
		EncodeTestCase{
			Name:         "characters of three and four bytes",
			Text:         mixed,
			Expected:     byteValues(mixed),
			Vocabulary:   v,
			WrongAnswers: []wrongAnswer{{Tokens: codePoints(mixed), Hint: "Your program printed code points. Print the bytes of the text's UTF-8 encoding."}},
		},
		DecodeTestCase{
			Name:         "decode joins the bytes and reads them as UTF-8",
			Tokens:       []int{104, 195, 169},
			Expected:     "hé",
			WrongAnswers: []wrongAnswer{{Text: latin1([]byte{104, 195, 169}), Hint: latin1Hint}},
		},
		DecodeTestCase{
			Name:         "decode text with multi-byte characters",
			Tokens:       byteValues(decoded),
			Expected:     decoded,
			WrongAnswers: []wrongAnswer{{Text: latin1([]byte(decoded)), Hint: latin1Hint}},
		},
		DecodeTestCase{
			Name:     "decode a character of four bytes",
			Tokens:   byteValues(fourByteText),
			Expected: fourByteText,
			WrongAnswers: []wrongAnswer{
				{Text: fourByteWord + " �", Hint: "Your program replaced a character of four bytes with U+FFFD. Characters from U+10000 on, like emoji, take four bytes in UTF-8, starting with a byte from 240 to 244."},
				{Text: fourByteWord + " ����", Hint: "Your program replaced each byte of a character of four bytes with U+FFFD. Characters from U+10000 on, like emoji, take four bytes in UTF-8, starting with a byte from 240 to 244."},
				{Text: latin1([]byte(fourByteText)), Hint: latin1Hint},
			},
		},
		DecodeTestCase{
			Name:         "spaces at the start and end are kept",
			Tokens:       byteValues(padded),
			Expected:     padded,
			WrongAnswers: []wrongAnswer{{Text: strings.TrimSpace(padded), Hint: "Your program took the spaces off the ends of the text. Print the decoded text exactly, followed by one newline."}},
		},
		DecodeTestCase{
			Name:         "half a character becomes U+FFFD",
			Tokens:       []int{104, 195},
			Expected:     "h�",
			WrongAnswers: []wrongAnswer{{Text: "h", Hint: "Your program dropped the invalid byte. Replace it with U+FFFD (�), as tiktoken's decode does with errors=\"replace\"."}},
		},
		DecodeTestCase{
			Name:     "byte 255 becomes U+FFFD",
			Tokens:   byteValues(string(ffBytes)),
			Expected: ffWords[0] + "�" + ffWords[1],
			WrongAnswers: []wrongAnswer{{
				Text: ffWords[0] + ffWords[1],
				Hint: "Your program dropped byte 255. No UTF-8 character uses it, so it becomes U+FFFD (�), as tiktoken's decode does with errors=\"replace\".",
			}},
		},
		DecodeTestCase{
			Name:     "a cut-off character becomes one U+FFFD",
			Tokens:   byteValues(string(truncated)),
			Expected: lossyUTF8(truncated),
			WrongAnswers: []wrongAnswer{
				{Text: words[0] + "�� " + words[1], Hint: "Your program replaced each invalid byte with its own U+FFFD. The two bytes start one character that's cut off, so they're replaced by one U+FFFD, as Python's errors=\"replace\" does."},
				{Text: words[0] + " " + words[1], Hint: "Your program dropped the invalid bytes. Replace them with U+FFFD (�), as tiktoken's decode does with errors=\"replace\"."},
			},
		},
		DecodeTestCase{
			Name:     "two cut-off characters in a row become two U+FFFD",
			Tokens:   byteValues(string(twoCutOffCharacters)),
			Expected: lossyUTF8(twoCutOffCharacters),
			WrongAnswers: []wrongAnswer{
				{Text: "h�i", Hint: "Your program replaced the whole run of invalid bytes with one U+FFFD. 195 starts one character and 230 151 starts another, so each cut-off character becomes its own U+FFFD, as Python's errors=\"replace\" does."},
				{Text: "h���i", Hint: "Your program replaced each invalid byte with its own U+FFFD. 230 151 is the start of one cut-off character, so it becomes one U+FFFD, as Python's errors=\"replace\" does."},
				{Text: "hi", Hint: "Your program dropped the invalid bytes. Replace them with U+FFFD (�), as tiktoken's decode does with errors=\"replace\"."},
			},
		},
	})
}
