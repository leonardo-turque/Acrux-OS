package http

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"acrux-os/backend/internal/operations"
)

type financialTransactionRequest struct {
	Type            string `json:"type"`
	AmountCents     int64  `json:"amount_cents"`
	Date            string `json:"date"`
	Category        string `json:"category"`
	PaymentMethod   string `json:"payment_method"`
	SourceType      string `json:"source_type"`
	SourceName      string `json:"source_name"`
	DestinationType string `json:"destination_type"`
	DestinationName string `json:"destination_name"`
	Description     string `json:"description"`
	Notes           string `json:"notes"`
}

func (s *Server) financeListTransactions(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListFinancialTransactions(r.Context(), p.ID, p.Admin, financialFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) financeGetTransaction(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	item, err := s.ops.GetFinancialTransaction(r.Context(), p.ID, p.Admin, r.PathValue("id"))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) financeCreateTransaction(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	input, ok := decodeFinancialInput(w, r)
	if !ok {
		return
	}
	item, err := s.ops.CreateFinancialTransaction(r.Context(), p.ID, p.Admin, input)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) financeUpdateTransaction(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	input, ok := decodeFinancialInput(w, r)
	if !ok {
		return
	}
	item, err := s.ops.UpdateFinancialTransaction(r.Context(), p.ID, p.Admin, r.PathValue("id"), input)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) financeCancelTransaction(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	if err := s.ops.CancelFinancialTransaction(r.Context(), p.ID, p.Admin, r.PathValue("id")); err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "movimentação cancelada"})
}

func (s *Server) financeSummary(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	data, err := s.ops.FinancialSummary(r.Context(), p.ID, p.Admin, financialFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) financeIncomeReport(w http.ResponseWriter, r *http.Request) {
	s.financeTypedReport(w, r, "entrada", "source")
}

func (s *Server) financeExpenseReport(w http.ResponseWriter, r *http.Request) {
	s.financeTypedReport(w, r, "saida", "destination")
}

func (s *Server) financePaymentMethodsReport(w http.ResponseWriter, r *http.Request) {
	s.financeGroupedReport(w, r, "payment_method")
}

func (s *Server) financeMonthlyReport(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.FinancialMonthlyReport(r.Context(), p.ID, p.Admin, financialFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) financeAnnualReport(w http.ResponseWriter, r *http.Request) {
	filters := financialFiltersFromRequest(r)
	year := strings.TrimSpace(r.URL.Query().Get("year"))
	if year != "" {
		filters.From = year + "-01-01"
		filters.To = year + "-12-31"
	}
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	summary, err := s.ops.FinancialSummary(r.Context(), p.ID, p.Admin, filters)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	months, err := s.ops.FinancialMonthlyReport(r.Context(), p.ID, p.Admin, filters)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "items": months})
}

func (s *Server) financeExportCSV(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.ListFinancialTransactions(r.Context(), p.ID, p.Admin, financialFiltersFromRequest(r))
	if err != nil {
		writeOperationError(w, err)
		return
	}
	_ = s.ops.RecordExport(r.Context(), p.ID, "finance", "csv", map[string]any{"query": r.URL.RawQuery})
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="relatorio-financeiro-acrux-os.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Data", "Tipo", "Valor", "Categoria", "Forma de pagamento", "Origem/Destino", "Nome", "Descrição", "Status", "Responsável"})
	for _, item := range items {
		directionType := item.SourceType
		directionName := item.SourceName
		if item.Type == "saida" {
			directionType = item.DestinationType
			directionName = item.DestinationName
		}
		_ = writer.Write([]string{
			item.Date.Format("2006-01-02"),
			item.Type,
			fmt.Sprintf("%.2f", float64(item.AmountCents)/100),
			item.Category,
			item.PaymentMethod,
			directionType,
			directionName,
			item.Description,
			item.Status,
			item.CreatedByName,
		})
	}
	writer.Flush()
}

func (s *Server) financeTypedReport(w http.ResponseWriter, r *http.Request, transactionType, groupBy string) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	filters := financialFiltersFromRequest(r)
	filters.Type = transactionType
	items, err := s.ops.ListFinancialTransactions(r.Context(), p.ID, p.Admin, filters)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	summary, err := s.ops.FinancialSummary(r.Context(), p.ID, p.Admin, filters)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	groups, err := s.ops.FinancialGroupedReport(r.Context(), p.ID, p.Admin, filters, groupBy)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	categories, err := s.ops.FinancialGroupedReport(r.Context(), p.ID, p.Admin, filters, "category")
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"summary": summary, "items": items, "groups": groups, "categories": categories})
}

func (s *Server) financeGroupedReport(w http.ResponseWriter, r *http.Request, groupBy string) {
	p, ok := s.requestPrincipal(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "autenticação inválida")
		return
	}
	items, err := s.ops.FinancialGroupedReport(r.Context(), p.ID, p.Admin, financialFiltersFromRequest(r), groupBy)
	if err != nil {
		writeOperationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func decodeFinancialInput(w http.ResponseWriter, r *http.Request) (operations.FinancialTransactionInput, bool) {
	var req financialTransactionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "dados inválidos")
		return operations.FinancialTransactionInput{}, false
	}
	date, err := time.Parse("2006-01-02", strings.TrimSpace(req.Date))
	if err != nil {
		writeError(w, http.StatusBadRequest, "data inválida")
		return operations.FinancialTransactionInput{}, false
	}
	return operations.FinancialTransactionInput{
		Type: req.Type, AmountCents: req.AmountCents, Date: date, Category: req.Category, PaymentMethod: req.PaymentMethod,
		SourceType: req.SourceType, SourceName: req.SourceName, DestinationType: req.DestinationType, DestinationName: req.DestinationName,
		Description: req.Description, Notes: req.Notes,
	}, true
}

func financialFiltersFromRequest(r *http.Request) operations.FinancialFilters {
	q := r.URL.Query()
	minAmount, _ := strconv.ParseInt(q.Get("min_amount_cents"), 10, 64)
	maxAmount, _ := strconv.ParseInt(q.Get("max_amount_cents"), 10, 64)
	return operations.FinancialFilters{
		Type: q.Get("type"), From: q.Get("from"), To: q.Get("to"), Category: q.Get("category"), PaymentMethod: q.Get("payment_method"),
		DirectionName: q.Get("direction_name"), CreatedByUserID: q.Get("created_by_user_id"), Status: q.Get("status"), Sort: q.Get("sort"),
		MinAmountCents: minAmount, MaxAmountCents: maxAmount,
	}
}
