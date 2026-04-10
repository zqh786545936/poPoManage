package scanner

import (
	"strings"
	"unicode"
)

func normalizeExtractedText(text string) string {
	replacer := strings.NewReplacer(
		"\r\n", "\n",
		"\r", "\n",
		"\u0007", "\n",
		"\u000b", "\n",
		"\u000c", "\n",
		"\u001e", "",
		"\u001f", "",
	)
	text = replacer.Replace(text)

	var builder strings.Builder
	lastWasNewline := false
	for _, r := range text {
		switch {
		case r == '\n':
			if lastWasNewline {
				continue
			}
			builder.WriteRune('\n')
			lastWasNewline = true
		case r == '\t':
			builder.WriteRune('\t')
			lastWasNewline = false
		case unicode.IsControl(r):
			continue
		default:
			builder.WriteRune(r)
			lastWasNewline = false
		}
	}

	return strings.TrimSpace(builder.String())
}

func readableTextScore(text string) int {
	score := 0
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			score += 8
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			score += 4
		case unicode.IsSpace(r):
			score += 1
		case unicode.IsPunct(r):
			score += 2
		case unicode.IsSymbol(r):
			score += 1
		case unicode.IsControl(r):
			score -= 6
		default:
			score -= 2
		}
	}
	return score
}
