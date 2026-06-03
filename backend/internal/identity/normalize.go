package identity

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func NormalizeFullName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}

	upper := strings.ToUpper(trimmed)
	noAccents := removeDiacritics(upper)
	parts := strings.Fields(noAccents)
	return strings.Join(parts, " ")
}

func removeDiacritics(input string) string {
	t := norm.NFD.String(input)
	buf := make([]rune, 0, len(t))
	for _, r := range t {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		buf = append(buf, r)
	}
	return string(buf)
}
