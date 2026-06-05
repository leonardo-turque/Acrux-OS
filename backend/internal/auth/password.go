package auth

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	ErrWeakPassword = errors.New("senha fraca")
	pwdUpperRegex   = regexp.MustCompile(`[A-Z]`)
	pwdLowerRegex   = regexp.MustCompile(`[a-z]`)
	pwdDigitRegex   = regexp.MustCompile(`[0-9]`)
	pwdSymRegex     = regexp.MustCompile(`[!@#$%&*?_\-.+=]`)
)

type Argon2Config struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

func DefaultArgon2Config() Argon2Config {
	return Argon2Config{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: mínimo de 8 caracteres", ErrWeakPassword)
	}
	if !pwdUpperRegex.MatchString(password) {
		return fmt.Errorf("%w: falta letra maiúscula", ErrWeakPassword)
	}
	if !pwdLowerRegex.MatchString(password) {
		return fmt.Errorf("%w: falta letra minúscula", ErrWeakPassword)
	}
	if !pwdDigitRegex.MatchString(password) {
		return fmt.Errorf("%w: falta número", ErrWeakPassword)
	}
	if !pwdSymRegex.MatchString(password) {
		return fmt.Errorf("%w: falta símbolo", ErrWeakPassword)
	}
	return nil
}

func HashPassword(password string, cfg Argon2Config) (string, error) {
	salt, err := randomBytes(cfg.SaltLength)
	if err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, cfg.Iterations, cfg.Memory, cfg.Parallelism, cfg.KeyLength)
	encoded := fmt.Sprintf("argon2id$%d$%d$%d$%x$%x", cfg.Memory, cfg.Iterations, cfg.Parallelism, salt, hash)
	return encoded, nil
}

func ComparePassword(encoded, candidate string, cfg Argon2Config) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "argon2id" {
		return false, errors.New("hash de senha inválido")
	}

	memory, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		return false, errors.New("hash de senha inválido")
	}
	iterations, err := strconv.ParseUint(parts[2], 10, 32)
	if err != nil {
		return false, errors.New("hash de senha inválido")
	}
	parallelism, err := strconv.ParseUint(parts[3], 10, 8)
	if err != nil {
		return false, errors.New("hash de senha inválido")
	}

	salt, err := decodeHex(parts[4])
	if err != nil {
		return false, err
	}
	expected, err := decodeHex(parts[5])
	if err != nil {
		return false, err
	}

	actual := argon2.IDKey(
		[]byte(candidate),
		salt,
		uint32(iterations),
		uint32(memory),
		uint8(parallelism),
		uint32(len(expected)),
	)
	if subtle.ConstantTimeCompare(expected, actual) == 1 {
		return true, nil
	}
	return false, nil
}
