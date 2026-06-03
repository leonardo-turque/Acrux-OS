package identity

import (
	"errors"
	"net/mail"
	"strings"
)

const MemberEmailDomain = "siriusrobocep.com"

var ErrInvalidEmail = errors.New("email inválido")

func NormalizeMemberEmail(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	if value == "" {
		return "", ErrInvalidEmail
	}

	if strings.Contains(value, "@") {
		local, domain, ok := strings.Cut(value, "@")
		if !ok || strings.Contains(domain, "@") || domain != MemberEmailDomain {
			return "", ErrInvalidEmail
		}
		normalizedLocal, err := NormalizeMemberEmailLocalPart(local)
		if err != nil {
			return "", err
		}
		return normalizedLocal + "@" + MemberEmailDomain, nil
	}

	local, err := NormalizeMemberEmailLocalPart(value)
	if err != nil {
		return "", err
	}
	return local + "@" + MemberEmailDomain, nil
}

func NormalizeMemberEmailLocalPart(input string) (string, error) {
	local := strings.ToLower(strings.TrimSpace(input))
	if local == "" || len(local) > 64 || strings.Contains(local, "@") || strings.ContainsAny(local, " \t\r\n") {
		return "", ErrInvalidEmail
	}
	if strings.HasPrefix(local, ".") || strings.HasSuffix(local, ".") || strings.Contains(local, "..") {
		return "", ErrInvalidEmail
	}
	for _, r := range local {
		if r >= 'a' && r <= 'z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if strings.ContainsRune("._+-", r) {
			continue
		}
		return "", ErrInvalidEmail
	}
	return local, nil
}

func NormalizeEmailAddress(input string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(input))
	if email == "" || strings.ContainsAny(email, " \t\r\n") {
		return "", ErrInvalidEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", ErrInvalidEmail
	}
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || domain == "" || !strings.Contains(domain, ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}
