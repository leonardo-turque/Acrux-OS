package operations

import (
	"strings"
	"testing"
)

func TestValidateProductInputRequiresIntegerMoneyAndMinimumQuantity(t *testing.T) {
	valid := ProductInput{
		Name:                "Botom",
		SalePriceCents:      300,
		CostPriceCents:      120,
		MinimumSaleQuantity: 10,
		Status:              "active",
	}
	if err := validateProductInput(valid); err != nil {
		t.Fatalf("expected valid product, got %v", err)
	}

	cases := []ProductInput{
		{SalePriceCents: 300, CostPriceCents: 120, MinimumSaleQuantity: 10, Status: "active"},
		{Name: "Botom", SalePriceCents: 0, CostPriceCents: 120, MinimumSaleQuantity: 10, Status: "active"},
		{Name: "Botom", SalePriceCents: 300, CostPriceCents: -1, MinimumSaleQuantity: 10, Status: "active"},
		{Name: "Botom", SalePriceCents: 300, CostPriceCents: 120, MinimumSaleQuantity: 0, Status: "active"},
		{Name: "Botom", SalePriceCents: 300, CostPriceCents: 120, MinimumSaleQuantity: 10, Status: "deleted"},
	}
	for _, tc := range cases {
		if err := validateProductInput(tc); err != ErrInvalidInput {
			t.Fatalf("expected ErrInvalidInput for %+v, got %v", tc, err)
		}
	}
}

func TestProductMarshalCalculatesProfitFields(t *testing.T) {
	product := Product{
		ID:                  "product-1",
		Name:                "Botom",
		SalePriceCents:      300,
		CostPriceCents:      120,
		MinimumSaleQuantity: 10,
		Status:              "active",
	}
	data, err := product.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}
	text := string(data)
	for _, expected := range []string{`"unit_profit_cents":180`, `"minimum_sale_revenue_cents":3000`, `"minimum_sale_cost_cents":1200`, `"minimum_sale_profit_cents":1800`} {
		if !strings.Contains(text, expected) {
			t.Fatalf("expected %s in %s", expected, text)
		}
	}
}
