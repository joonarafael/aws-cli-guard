package complete

import (
	"strings"
	"unicode"
)

type completionContext struct {
	words             []string
	prefix            string
	completingNewWord bool
}

func parseCompletion(line string, point int) completionContext {
	if point < 0 {
		point = 0
	}

	if point > len(line) {
		point = len(line)
	}

	text := line[:point]

	trimmed := strings.TrimRightFunc(text, unicode.IsSpace)
	completingNewWord := len(trimmed) < len(text)

	var (
		words  []string
		prefix string
	)

	if completingNewWord {
		words = fieldsASCII(text)
		prefix = ""

		return completionContext{
			words:             words,
			prefix:            prefix,
			completingNewWord: true,
		}
	}

	lastSpace := strings.LastIndexFunc(trimmed, unicode.IsSpace)
	if lastSpace < 0 {
		return completionContext{
			words:             nil,
			prefix:            trimmed,
			completingNewWord: false,
		}
	}

	prefix = trimmed[lastSpace+1:]
	words = fieldsASCII(trimmed[:lastSpace])

	return completionContext{
		words:             words,
		prefix:            prefix,
		completingNewWord: false,
	}
}

func fieldsASCII(text string) []string {
	return strings.FieldsFunc(text, unicode.IsSpace)
}
