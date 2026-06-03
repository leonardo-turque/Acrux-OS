package identity

import "testing"

func TestValidateCPF(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{name: "valid formatted", input: "529.982.247-25", valid: true},
		{name: "valid plain", input: "52998224725", valid: true},
		{name: "invalid repeated", input: "11111111111", valid: false},
		{name: "invalid check digit", input: "52998224726", valid: false},
		{name: "invalid size", input: "123", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCPF(tt.input)
			if tt.valid && err != nil {
				t.Fatalf("expected valid, got err: %v", err)
			}
			if !tt.valid && err == nil {
				t.Fatalf("expected invalid cpf")
			}
		})
	}
}

func TestNormalizeAndMaskCPF(t *testing.T) {
	cpf := NormalizeCPF("529.982.247-25")
	if cpf != "52998224725" {
		t.Fatalf("expected normalized cpf, got %s", cpf)
	}

	masked := MaskCPF(cpf)
	if masked != "***.***.***-25" {
		t.Fatalf("unexpected mask: %s", masked)
	}
}
