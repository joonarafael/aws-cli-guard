package complete

import (
	"aws-cli-guard/internal/environ"
	"io"
	"strings"
)

// Run prints completion candidates for the current COMP_LINE to stdout.
func Run(env []string, stdout io.Writer) {
	line, _ := environ.Lookup(envCompLine, env)
	pointStr, _ := environ.Lookup(envCompPoint, env)

	point := parseCompPoint(pointStr, len(line))
	ctx := parseCompletion(line, point)

	words := stripProgName(ctx.words)
	candidates := candidatesFor(words, ctx.prefix, ctx.completingNewWord, env)

	emitMatches(stdout, candidates, ctx.prefix)
}

func parseCompPoint(raw string, lineLen int) int {
	if raw == "" {
		return lineLen
	}

	point := 0

	for _, digit := range raw {
		if digit < '0' || digit > '9' {
			return lineLen
		}

		const digitBase = 10

		point = point*digitBase + int(digit-'0')
	}

	if point > lineLen {
		return lineLen
	}

	return point
}

func stripProgName(words []string) []string {
	if len(words) == 0 {
		return words
	}

	first := words[0]
	if first == "aws-guard" || strings.HasSuffix(first, "/aws-guard") {
		return words[1:]
	}

	return words
}
