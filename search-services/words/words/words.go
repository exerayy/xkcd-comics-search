package words

import (
	"context"
	"strings"
	"unicode"

	"github.com/kljensen/snowball/english"
)

func Norm(ctx context.Context, phrase string) ([]string, error) {
	phrase = strings.ToLower(phrase)

	words := strings.FieldsFunc(phrase, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	lenWords := len(words)
	result := make([]string, 0, lenWords)
	seenWords := make(map[string]struct{}, lenWords)

	for _, w := range words {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		if english.IsStopWord(w) {
			continue
		}

		normWord := english.Stem(w, false)

		_, exist := seenWords[normWord]
		if exist {
			continue
		}

		seenWords[normWord] = struct{}{}
		result = append(result, normWord)
	}

	return result, nil
}
