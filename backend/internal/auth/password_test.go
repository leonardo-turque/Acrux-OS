package auth

import "testing"

func TestValidatePasswordStrength(t *testing.T) {
	if err := ValidatePasswordStrength("abc"); err == nil {
		t.Fatalf("expected weak password error")
	}
	if err := ValidatePasswordStrength("Acrux#26"); err != nil {
		t.Fatalf("expected valid password, got %v", err)
	}
}

func TestValidatePasswordStrengthRejectsMissingRequirements(t *testing.T) {
	cases := []string{
		"Acrx#26",
		"acrux#26",
		"ACRUX#26",
		"Acrux###",
		"Acrux2026",
		"Acrux^26",
	}
	for _, password := range cases {
		if err := ValidatePasswordStrength(password); err == nil {
			t.Fatalf("expected weak password error for %q", password)
		}
	}
}

func TestHashAndComparePassword(t *testing.T) {
	cfg := DefaultArgon2Config()
	hash, err := HashPassword("Acrux#2026", cfg)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	ok, err := ComparePassword(hash, "Acrux#2026", cfg)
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
