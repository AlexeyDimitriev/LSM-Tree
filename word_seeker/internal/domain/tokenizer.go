package domain

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
	// "golang.org/x/text/language"
)

type Tokenizer struct {
	language string
	word_regexp *regexp.Regexp
	need_stem bool
}

func NewTokenizer(language string) *Tokenizer {
	return &Tokenizer{
		language: language,
		word_regexp: regexp.MustCompile(`[\$\p{L}\p{N}]+`),
		need_stem: true,
	}
}

func NewTokenizerWithoutStemming(language string) *Tokenizer {
	return &Tokenizer{
		language:  language,
		word_regexp: regexp.MustCompile(`[\$\p{L}\p{N}]+`),
		need_stem: false,
	}
}

func (t *Tokenizer) Tokenize(text string) []string {
	text = strings.ToLower(text)

	rawTokens := t.word_regexp.FindAllString(text, -1)

	res := make([]string, 0, len(rawTokens))

	for _, token := range rawTokens {
		token = strings.TrimFunc(token, func(r rune) bool {
			return r != '$' && !unicode.IsLetter(r) && !unicode.IsNumber(r)
		})

		if token == "" {
			continue
		}

		if t.need_stem {
			if _, ok := StopWords[t.language][token]; ok {
				continue
			}
		}
		
		stemmed := token

		if t.need_stem {
			stemmed = t.Stem(token)
			if stemmed == "" {
				continue
			}
		}

		res = append(res, stemmed)
	}

	return res
}

func (t *Tokenizer) Stem(word string) string {
	res, err := snowball.Stem(word, t.language, true)
	if err != nil {
		return word
	}

	return res
}

func (t *Tokenizer) GetLanguage() string {
	return t.language
}
