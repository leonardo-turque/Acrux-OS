package facial

import "testing"

func TestCosineDistance(t *testing.T) {
	a := []float64{1, 0, 0}
	b := []float64{1, 0, 0}
	d, err := CosineDistance(a, b)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if d > 0.000001 {
		t.Fatalf("expected near zero distance, got %f", d)
	}

	c := []float64{0, 1, 0}
	d, err = CosineDistance(a, c)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if d < 0.99 {
		t.Fatalf("expected high distance, got %f", d)
	}
}
