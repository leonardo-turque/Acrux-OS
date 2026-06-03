package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	SessionID string `json:"sid"`
	UserID    string `json:"sub"`
	Issuer    string `json:"iss"`
	Exp       int64  `json:"exp"`
	Iat       int64  `json:"iat"`
}

func NewSignedToken(secret string, claims Claims) (string, error) {
	headerRaw := []byte(`{"alg":"HS256","typ":"JWT"}`)
	payloadRaw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	header := base64.RawURLEncoding.EncodeToString(headerRaw)
	payload := base64.RawURLEncoding.EncodeToString(payloadRaw)
	signingInput := header + "." + payload

	sig := signHMACSHA256([]byte(secret), []byte(signingInput))
	token := signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
	return token, nil
}

func ParseAndVerifyToken(token, secret string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("token inválido")
	}

	signingInput := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Claims{}, errors.New("assinatura inválida")
	}

	expected := signHMACSHA256([]byte(secret), []byte(signingInput))
	if !hmac.Equal(sig, expected) {
		return Claims{}, errors.New("assinatura inválida")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, errors.New("payload inválido")
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, errors.New("claims inválidos")
	}
	if now.Unix() > claims.Exp {
		return Claims{}, errors.New("token expirado")
	}
	return claims, nil
}

func NewOpaqueToken(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gerar token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashOpaqueToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func signHMACSHA256(secret, payload []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	return mac.Sum(nil)
}
