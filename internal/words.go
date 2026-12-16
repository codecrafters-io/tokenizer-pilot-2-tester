package internal

import (
	"strings"

	"github.com/codecrafters-io/tester-utils/random"
)

// Lowercase words of five or more letters, many with a doubled letter.
var lowercaseWords = []string{
	"banana", "butter", "yellow", "summer", "mirror", "pepper", "rabbit", "kitten", "hollow", "ladder",
	"bottle", "cookie", "puzzle", "bubble", "tunnel", "garden", "window", "pillow", "forest", "marble",
	"candle", "pocket", "rocket", "basket", "jungle", "meadow", "cobalt", "walnut", "lemon", "otter",
	"zipper", "silver", "river", "letter", "coffee", "falcon", "harbor", "velvet", "wizard", "copper",
}

// Words with characters of two, three and four bytes in UTF-8. Every character was in Unicode 9 or earlier.
var multiByteWords = []string{
	"café", "naïve", "jalapeño", "über", "señor", "crème", "日本", "東京", "世界", "привет", "мир", "γειά", "Ωμέγα",
	"שלום", "안녕", "€uro",
}

var emoji = []string{"👋", "🙂", "🎉", "🚀", "😉", "🌍"}

var punctuation = []string{"!", "?", ",", ".", ";", ":", "...", "!?", "&", "#"}

func randomLowercaseWord() string {
	return random.RandomElementFromArray(lowercaseWords)
}

// randomDistinctWords picks n different lowercase words.
func randomDistinctWords(n int) []string {
	return random.RandomElementsFromArray(lowercaseWords, n)
}

func capitalized(word string) string {
	return strings.ToUpper(word[:1]) + word[1:]
}

func randomDigits(n int) string {
	digits := make([]byte, n)
	for i := range digits {
		digits[i] = byte('0' + random.RandomInt(0, 10))
	}
	if digits[0] == '0' {
		digits[0] = byte('1' + random.RandomInt(0, 9))
	}
	return string(digits)
}
