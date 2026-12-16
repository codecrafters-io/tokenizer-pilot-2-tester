package internal

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"sync"
)

// cl100k_base.tiktoken, GPT-4's ranks file, from
// https://openaipublic.blob.core.windows.net/encodings/cl100k_base.tiktoken (sha256
// 223921b76ee99bde995b7ff738513eef100fb51d18c93597a113bcffe865b2a7), gzipped.
//
//go:embed assets/cl100k_base.tiktoken.gz
var cl100kBaseGzipped []byte

// cl100kSpecialTokens are cl100k_base's special tokens, from tiktoken_ext/openai_public.py. They aren't in the
// ranks file.
var cl100kSpecialTokens = map[string]int{
	"<|endoftext|>":   100257,
	"<|fim_prefix|>":  100258,
	"<|fim_middle|>":  100259,
	"<|fim_suffix|>":  100260,
	"<|endofprompt|>": 100276,
}

var loadCl100k = sync.OnceValues(func() ([]byte, *Vocabulary) {
	reader, err := gzip.NewReader(bytes.NewReader(cl100kBaseGzipped))
	if err != nil {
		panic(err)
	}
	contents, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}
	vocabulary, err := ParseTiktokenFile(contents)
	if err != nil {
		panic(err)
	}
	return contents, vocabulary
})

// cl100kBaseFile is the contents of cl100k_base.tiktoken.
func cl100kBaseFile() []byte {
	contents, _ := loadCl100k()
	return contents
}

func cl100kBaseVocabulary() *Vocabulary {
	_, vocabulary := loadCl100k()
	return vocabulary
}
