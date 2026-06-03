package identity

import "testing"

func TestNormalizeFullName(t *testing.T) {
	name := NormalizeFullName("  João   da  Silva  ")
	if name != "JOAO DA SILVA" {
		t.Fatalf("expected JOAO DA SILVA, got %s", name)
	}
}
