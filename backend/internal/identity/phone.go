package identity

import (
	"fmt"
	"regexp"
	"strings"
)

var phoneDigits = regexp.MustCompile(`\D+`)

func NormalizeBRPhone(input string) (string, error) {
	digits := phoneDigits.ReplaceAllString(strings.TrimSpace(input), "")
	if strings.HasPrefix(digits, "55") && (len(digits) == 12 || len(digits) == 13) {
		digits = strings.TrimPrefix(digits, "55")
	}
	if len(digits) != 10 && len(digits) != 11 {
		return "", fmt.Errorf("telefone deve ter DDD e 10 ou 11 dígitos")
	}
	ddd := digits[:2]
	if ddd[0] == '0' {
		return "", fmt.Errorf("ddd inválido")
	}
	return "+55" + digits, nil
}
