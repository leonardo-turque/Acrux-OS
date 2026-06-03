package identity

import "testing"

func TestNormalizeMemberEmailBuildsDomainFromLocalPart(t *testing.T) {
	got, err := NormalizeMemberEmail("Leonardo.Turque")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "leonardo.turque@siriusrobocep.com" {
		t.Fatalf("unexpected email: %s", got)
	}
}

func TestNormalizeMemberEmailAcceptsOnlySiriusDomain(t *testing.T) {
	got, err := NormalizeMemberEmail("leonardo@siriusrobocep.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "leonardo@siriusrobocep.com" {
		t.Fatalf("unexpected email: %s", got)
	}

	if _, err := NormalizeMemberEmail("leonardo@gmail.com"); err == nil {
		t.Fatalf("expected different domain to be rejected")
	}
}

func TestNormalizeMemberEmailRejectsInvalidLocalPart(t *testing.T) {
	for _, input := range []string{"leo nardo", "leonardo@", ".leonardo", "leonardo.", "leo..nardo"} {
		if _, err := NormalizeMemberEmail(input); err == nil {
			t.Fatalf("expected %q to be rejected", input)
		}
	}
}

func TestNormalizeEmailAddressAcceptsResponsibleEmailDomains(t *testing.T) {
	for _, input := range []string{"Responsavel@Gmail.com", "responsavel@dominio.com.br"} {
		if _, err := NormalizeEmailAddress(input); err != nil {
			t.Fatalf("expected %q to be accepted: %v", input, err)
		}
	}
}
