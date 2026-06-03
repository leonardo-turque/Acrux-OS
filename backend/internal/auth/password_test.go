package auth

import "testing"

func TestValidatePasswordStrength(t *testing.T) {
	if err := ValidatePasswordStrength("abc"); err == nil {
		t.Fatalf("expected weak password error")
	}
	if err := ValidatePasswordStrength("Sirius#2026"); err != nil {
		t.Fatalf("expected valid password, got %v", err)
	}
}

func TestHashAndComparePassword(t *testing.T) {
	cfg := DefaultArgon2Config()
	hash, err := HashPassword("Sirius#2026", cfg)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	ok, err := ComparePassword(hash, "Sirius#2026", cfg)
	if err != nil {
		t.Fatalf("compare error: %v", err)
	}
	if !ok {
		t.Fatalf("expected password match")
	}

	ok, err = ComparePassword(hash, "wrong", cfg)
	if err != nil {
		t.Fatalf("compare error: %v", err)
	}
	if ok {
		t.Fatalf("expected password mismatch")
	}
}
