package identity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var ErrInvalidCPF = errors.New("cpf inválido")

func NormalizeCPF(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func ValidateCPF(input string) error {
	cpf := NormalizeCPF(input)
	if len(cpf) != 11 {
		return ErrInvalidCPF
	}

	allSame := true
	for i := 1; i < len(cpf); i++ {
		if cpf[i] != cpf[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return ErrInvalidCPF
	}

	d1 := calcCPFDigit(cpf[:9], 10)
	d2 := calcCPFDigit(cpf[:10], 11)

	if d1 != int(cpf[9]-'0') || d2 != int(cpf[10]-'0') {
		return ErrInvalidCPF
	}
	return nil
}

func MaskCPF(input string) string {
	cpf := NormalizeCPF(input)
	if len(cpf) != 11 {
		return "***.***.***-**"
	}
	return fmt.Sprintf("***.***.***-%s", cpf[9:11])
}

func FormatCPF(input string) string {
	cpf := NormalizeCPF(input)
	if len(cpf) != 11 {
		return cpf
	}
	return fmt.Sprintf("%s.%s.%s-%s", cpf[:3], cpf[3:6], cpf[6:9], cpf[9:11])
}

func CPFLast4(input string) string {
	cpf := NormalizeCPF(input)
	if len(cpf) < 4 {
		return ""
	}
	return cpf[len(cpf)-4:]
}

func HashCPF(normalizedCPF, pepper string) (string, error) {
	if len(normalizedCPF) != 11 {
		return "", ErrInvalidCPF
	}
	if pepper == "" {
		return "", errors.New("pepper obrigatório")
	}
	mac := hmac.New(sha256.New, []byte(pepper))
	_, _ = mac.Write([]byte(normalizedCPF))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func calcCPFDigit(part string, weightStart int) int {
	sum := 0
	weight := weightStart
	for _, r := range part {
		sum += int(r-'0') * weight
		weight--
	}
	res := (sum * 10) % 11
	if res == 10 {
		return 0
	}
	return res
}
