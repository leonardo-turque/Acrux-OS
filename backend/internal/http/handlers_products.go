package http

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"acrux-os/backend/internal/operations"
)

type productRequest struct {
	Name                string `json:"name"`
	Description         string `json:"description"`
	SalePriceCents      int64  `json:"sale_price_cents"`
	CostPriceCents      int64  `json:"cost_price_cents"`
	MinimumSaleQuantity int    `json:"minimum_sale_quantity"`
	Status              string `json:"status"`
}

type saleRequest struct {
	ProductID     string `json:"product_id"`
	Quantity      int    `json:"quantity"`
	PaymentMethod string `json:"payment_method"`
	BuyerName     string `json:"buyer_name"`
	Notes         string `json:"notes"`
	Date          string `json:"date"`
}

func (s *Server) productsList(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListProducts(r.Context(), p.ID, p.Admin, productFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) productsGet(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.GetProduct(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) productsCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	input, ok := decodeProductInput(w, r)
	if !ok {
		return
	}
	item, err := s.ops.CreateProduct(r.Context(), p.ID, p.Admin, input)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) productsUpdate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	input, ok := decodeProductInput(w, r)
	if !ok {
		return
	}
	item, err := s.ops.UpdateProduct(r.Context(), p.ID, p.Admin, r.PathValue("id"), input)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) productsActivate(w http.ResponseWriter, r *http.Request) {
	s.productSetStatus(w, r, "active")
}

func (s *Server) productsDeactivate(w http.ResponseWriter, r *http.Request) {
	s.productSetStatus(w, r, "inactive")
}

func (s *Server) productSetStatus(w http.ResponseWriter, r *http.Request, status string) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.SetProductStatus(r.Context(), p.ID, p.Admin, r.PathValue("id"), status)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) salesList(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListSales(r.Context(), p.ID, p.Admin, saleFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) salesGet(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.GetSale(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) salesCreate(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	input, ok := decodeSaleInput(w, r)
	if !ok {
		return
	}
	item, err := s.ops.CreateSale(r.Context(), p.ID, p.Admin, input)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) salesCancel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	if err := s.ops.CancelSale(r.Context(), p.ID, p.Admin, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "venda cancelada"})
}

func (s *Server) financeProductReport(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ProductSalesReport(r.Context(), p.ID, p.Admin, saleFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) financeProfitReport(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	filters := saleFiltersFromRequest(r)
	items, err := s.ops.ProductSalesReport(r.Context(), p.ID, p.Admin, filters)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	var gross, cost, profit int64
	var quantity, count int
	for _, item := range items {
		gross += item.GrossAmountCents
		cost += item.TotalCostCents
		profit += item.ProfitCents
		quantity += item.QuantitySold
		count += item.SalesCount
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"gross_amount_cents": gross,
		"total_cost_cents":   cost,
		"profit_cents":       profit,
		"quantity_sold":      quantity,
		"sales_count":        count,
		"items":              items,
	})
}

func decodeProductInput(w http.ResponseWriter, r *http.Request) (operations.ProductInput, bool) {
	var req productRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return operations.ProductInput{}, false
	}
	return operations.ProductInput{
		Name: req.Name, Description: req.Description, SalePriceCents: req.SalePriceCents,
		CostPriceCents: req.CostPriceCents, MinimumSaleQuantity: req.MinimumSaleQuantity, Status: req.Status,
	}, true
}

func decodeSaleInput(w http.ResponseWriter, r *http.Request) (operations.SaleInput, bool) {
	var req saleRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return operations.SaleInput{}, false
	}
	date := time.Now()
	if strings.TrimSpace(req.Date) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.Date))
		if err != nil {
			writeError(w, http.StatusBadRequest, "data inválida")
			return operations.SaleInput{}, false
		}
		date = parsed
	}
	return operations.SaleInput{
		ProductID: req.ProductID, Quantity: req.Quantity, PaymentMethod: req.PaymentMethod,
		BuyerName: req.BuyerName, Notes: req.Notes, Date: date,
	}, true
}

func productFiltersFromRequest(r *http.Request) operations.ProductFilters {
	q := r.URL.Query()
	status := strings.TrimSpace(q.Get("status"))
	active, _ := strconv.ParseBool(q.Get("active"))
	if active && status == "" {
		status = "active"
	}
	return operations.ProductFilters{Status: status, Search: q.Get("q"), Active: active}
}

func saleFiltersFromRequest(r *http.Request) operations.SaleFilters {
	q := r.URL.Query()
	return operations.SaleFilters{
		Status: q.Get("status"), ProductID: q.Get("product_id"), From: q.Get("from"), To: q.Get("to"),
	}
}
