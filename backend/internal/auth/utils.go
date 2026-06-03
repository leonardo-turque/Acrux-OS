package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func randomBytes(size uint32) ([]byte, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("gerar bytes aleatórios: %w", err)
	}
	return b, nil
}

func decodeHex(s string) ([]byte, error) {
	v, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("decodificar hex: %w", err)
	}
	return v, nil
}
