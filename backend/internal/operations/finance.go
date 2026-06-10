package operations

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

var validFinancialTypes = map[string]bool{"entrada": true, "saida": true}
var validFinancialStatuses = map[string]bool{"active": true, "cancelled": true}
var validPaymentMethods = map[string]bool{
	"pix": true, "dinheiro": true, "cartao_credito": true, "cartao_debito": true,
	"transferencia_bancaria": true, "boleto": true, "outro": true,
}
var validSourceTypes = map[string]bool{
	"patrocinio": true, "doacao": true, "venda": true, "evento": true,
	"reembolso": true, "contribuicao_membro": true, "outro": true,
}
var validDestinationTypes = map[string]bool{
	"compra_pecas": true, "compra_ferramentas": true, "transporte": true, "alimentacao": true,
	"inscricao": true, "evento": true, "manutencao": true, "reembolso": true, "outro": true,
}

type FinancialTransaction struct {
	ID              string         `json:"id"`
	Type            string         `json:"type"`
	AmountCents     int64          `json:"amount_cents"`
	Date            time.Time      `json:"-"`
	Category        string         `json:"category"`
	PaymentMethod   string         `json:"payment_method"`
	SourceType      string         `json:"source_type"`
	SourceName      string         `json:"source_name"`
	DestinationType string         `json:"destination_type"`
	DestinationName string         `json:"destination_name"`
	Description     string         `json:"description"`
	Notes           string         `json:"notes"`
	Status          string         `json:"status"`
	CreatedByUserID string         `json:"created_by_user_id"`
	CreatedByName   string         `json:"created_by_name"`
	UpdatedByUserID sql.NullString `json:"-"`
	UpdatedByName   string         `json:"updated_by_name"`
	CancelledByID   sql.NullString `json:"-"`
	CreatedAt       time.Time      `json:"-"`
	UpdatedAt       time.Time      `json:"-"`
	CancelledAt     sql.NullTime   `json:"-"`
}

func (t FinancialTransaction) MarshalJSON() ([]byte, error) {
	var updatedBy any
	if t.UpdatedByUserID.Valid {
		updatedBy = t.UpdatedByUserID.String
	}
	var cancelledBy any
	if t.CancelledByID.Valid {
		cancelledBy = t.CancelledByID.String
	}
	var cancelledAt any
	if t.CancelledAt.Valid {
		cancelledAt = t.CancelledAt.Time.UTC().Format(time.RFC3339)
	}
	return json.Marshal(struct {
		ID                string `json:"id"`
		Type              string `json:"type"`
		AmountCents       int64  `json:"amount_cents"`
		Date              string `json:"date"`
		Category          string `json:"category"`
		PaymentMethod     string `json:"payment_method"`
		SourceType        string `json:"source_type"`
		SourceName        string `json:"source_name"`
		DestinationType   string `json:"destination_type"`
		DestinationName   string `json:"destination_name"`
		Description       string `json:"description"`
		Notes             string `json:"notes"`
		Status            string `json:"status"`
		CreatedByUserID   string `json:"created_by_user_id"`
		CreatedByName     string `json:"created_by_name"`
		UpdatedByUserID   any    `json:"updated_by_user_id"`
		UpdatedByName     string `json:"updated_by_name"`
		CancelledByUserID any    `json:"cancelled_by_user_id"`
		CancelledAt       any    `json:"cancelled_at"`
		CreatedAt         string `json:"created_at"`
		UpdatedAt         string `json:"updated_at"`
	}{
		ID: t.ID, Type: t.Type, AmountCents: t.AmountCents, Date: t.Date.Format("2006-01-02"),
		Category: t.Category, PaymentMethod: t.PaymentMethod, SourceType: t.SourceType, SourceName: t.SourceName,
		DestinationType: t.DestinationType, DestinationName: t.DestinationName, Description: t.Description,
		Notes: t.Notes, Status: t.Status, CreatedByUserID: t.CreatedByUserID, CreatedByName: t.CreatedByName,
		UpdatedByUserID: updatedBy, UpdatedByName: t.UpdatedByName, CancelledByUserID: cancelledBy,
		CancelledAt: cancelledAt, CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: t.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

type FinancialTransactionInput struct {
	Type            string
	AmountCents     int64
	Date            time.Time
	Category        string
	PaymentMethod   string
	SourceType      string
	SourceName      string
	DestinationType string
	DestinationName string
	Description     string
	Notes           string
}

type FinancialFilters struct {
	Type, From, To, Category, PaymentMethod, DirectionName, CreatedByUserID, Status, Sort string
	MinAmountCents, MaxAmountCents                                                       int64
}

type FinancialReportGroup struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	TotalCents  int64  `json:"total_cents"`
	Count       int    `json:"count"`
	Month       string `json:"month,omitempty"`
	IncomeCents int64  `json:"income_cents,omitempty"`
	ExpenseCents int64 `json:"expense_cents,omitempty"`
	BalanceCents int64 `json:"balance_cents,omitempty"`
}

func normalizeFinancialInput(in FinancialTransactionInput) FinancialTransactionInput {
	in.Type = strings.TrimSpace(strings.ToLower(in.Type))
	in.Category = strings.TrimSpace(in.Category)
	in.PaymentMethod = strings.TrimSpace(strings.ToLower(in.PaymentMethod))
	in.SourceType = strings.TrimSpace(strings.ToLower(in.SourceType))
	in.SourceName = strings.TrimSpace(in.SourceName)
	in.DestinationType = strings.TrimSpace(strings.ToLower(in.DestinationType))
	in.DestinationName = strings.TrimSpace(in.DestinationName)
	in.Description = strings.TrimSpace(in.Description)
	in.Notes = strings.TrimSpace(in.Notes)
	return in
}

func validateFinancialInput(in FinancialTransactionInput) error {
	if !validFinancialTypes[in.Type] || in.AmountCents <= 0 || in.Date.IsZero() || in.Category == "" || in.Description == "" || !validPaymentMethods[in.PaymentMethod] {
		return ErrInvalidInput
	}
	if in.Type == "entrada" {
		if !validSourceTypes[in.SourceType] || in.SourceName == "" {
			return ErrInvalidInput
		}
		return nil
	}
	if !validDestinationTypes[in.DestinationType] || in.DestinationName == "" {
		return ErrInvalidInput
	}
	return nil
}

func (r *Repository) CreateFinancialTransaction(ctx context.Context, actorID string, admin bool, in FinancialTransactionInput) (FinancialTransaction, error) {
	ok, err := r.CanManageFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return FinancialTransaction{}, ErrForbidden
	}
	in = normalizeFinancialInput(in)
	if err := validateFinancialInput(in); err != nil {
		return FinancialTransaction{}, err
	}
	if in.Type == "entrada" {
		in.DestinationType, in.DestinationName = "", ""
	} else {
		in.SourceType, in.SourceName = "", ""
	}
	var id string
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO financial_transactions (
			type, amount_cents, transaction_date, category, payment_method, source_type, source_name,
			destination_type, destination_name, description, notes, created_by_user_id, updated_by_user_id
		)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),$10,$11,NULLIF($12,'00000000-0000-0000-0000-000000000000')::uuid,NULLIF($12,'00000000-0000-0000-0000-000000000000')::uuid)
		RETURNING id
	`, in.Type, in.AmountCents, in.Date, in.Category, in.PaymentMethod, in.SourceType, in.SourceName, in.DestinationType, in.DestinationName, in.Description, in.Notes, actorID).Scan(&id); err != nil {
		return FinancialTransaction{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "finance.transaction.created", "financial_transaction", id, "", map[string]any{"type": in.Type, "amount_cents": in.AmountCents})
	return r.GetFinancialTransaction(ctx, actorID, admin, id)
}

func (r *Repository) UpdateFinancialTransaction(ctx context.Context, actorID string, admin bool, id string, in FinancialTransactionInput) (FinancialTransaction, error) {
	ok, err := r.CanManageFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return FinancialTransaction{}, ErrForbidden
	}
	in = normalizeFinancialInput(in)
	if err := validateFinancialInput(in); err != nil {
		return FinancialTransaction{}, err
	}
	if in.Type == "entrada" {
		in.DestinationType, in.DestinationName = "", ""
	} else {
		in.SourceType, in.SourceName = "", ""
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE financial_transactions
		SET type=$2, amount_cents=$3, transaction_date=$4, category=$5, payment_method=$6,
		    source_type=NULLIF($7,''), source_name=NULLIF($8,''), destination_type=NULLIF($9,''), destination_name=NULLIF($10,''),
		    description=$11, notes=$12, updated_by_user_id=NULLIF($13,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
		WHERE id=$1 AND status='active'
	`, id, in.Type, in.AmountCents, in.Date, in.Category, in.PaymentMethod, in.SourceType, in.SourceName, in.DestinationType, in.DestinationName, in.Description, in.Notes, actorID)
	if err != nil {
		return FinancialTransaction{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return FinancialTransaction{}, ErrNotFound
	}
	_ = r.Audit(ctx, "user", actorID, "finance.transaction.updated", "financial_transaction", id, "", nil)
	return r.GetFinancialTransaction(ctx, actorID, admin, id)
}

func (r *Repository) CancelFinancialTransaction(ctx context.Context, actorID string, admin bool, id string) error {
	ok, err := r.CanManageFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return ErrForbidden
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE financial_transactions
		SET status='cancelled', cancelled_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid, cancelled_at=NOW(), updated_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
		WHERE id=$1 AND status='active'
	`, id, actorID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return r.Audit(ctx, "user", actorID, "finance.transaction.cancelled", "financial_transaction", id, "", nil)
}

func (r *Repository) GetFinancialTransaction(ctx context.Context, actorID string, admin bool, id string) (FinancialTransaction, error) {
	ok, err := r.CanViewFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return FinancialTransaction{}, ErrForbidden
	}
	rows, err := r.queryFinancialTransactions(ctx, FinancialFilters{}, "ft.id::text=$11", []any{id})
	if err != nil {
		return FinancialTransaction{}, err
	}
	if len(rows) == 0 {
		return FinancialTransaction{}, ErrNotFound
	}
	return rows[0], nil
}

func (r *Repository) ListFinancialTransactions(ctx context.Context, actorID string, admin bool, filters FinancialFilters) ([]FinancialTransaction, error) {
	ok, err := r.CanViewFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	return r.queryFinancialTransactions(ctx, filters, "", nil)
}

func (r *Repository) queryFinancialTransactions(ctx context.Context, filters FinancialFilters, extraWhere string, extraArgs []any) ([]FinancialTransaction, error) {
	args := []any{filters.Type, filters.From, filters.To, filters.Category, filters.PaymentMethod, filters.DirectionName, filters.CreatedByUserID, filters.Status, filters.MinAmountCents, filters.MaxAmountCents}
	args = append(args, extraArgs...)
	where := ""
	if extraWhere != "" {
		where = " AND " + extraWhere
	}
	order := "ft.transaction_date DESC, ft.created_at DESC"
	switch filters.Sort {
	case "date_asc":
		order = "ft.transaction_date ASC, ft.created_at ASC"
	case "amount_desc":
		order = "ft.amount_cents DESC"
	case "amount_asc":
		order = "ft.amount_cents ASC"
	case "type":
		order = "ft.type ASC, ft.transaction_date DESC"
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT ft.id::text, ft.type, ft.amount_cents, ft.transaction_date, ft.category, ft.payment_method,
		       COALESCE(ft.source_type,''), COALESCE(ft.source_name,''), COALESCE(ft.destination_type,''), COALESCE(ft.destination_name,''),
		       ft.description, ft.notes, ft.status, COALESCE(ft.created_by_user_id::text,''), COALESCE(c.full_name,''),
		       ft.updated_by_user_id::text, COALESCE(u.full_name,''), ft.cancelled_by_user_id::text, ft.cancelled_at, ft.created_at, ft.updated_at
		FROM financial_transactions ft
		LEFT JOIN users c ON c.id=ft.created_by_user_id
		LEFT JOIN users u ON u.id=ft.updated_by_user_id
		WHERE ($1='' OR ft.type=$1)
		  AND ($2='' OR ft.transaction_date >= $2::date)
		  AND ($3='' OR ft.transaction_date <= $3::date)
		  AND ($4='' OR ft.category ILIKE '%' || $4 || '%')
		  AND ($5='' OR ft.payment_method=$5)
		  AND ($6='' OR COALESCE(ft.source_name, ft.destination_name, '') ILIKE '%' || $6 || '%')
		  AND ($7='' OR ft.created_by_user_id::text=$7)
		  AND ($8='' OR ft.status=$8)
		  AND ($9::bigint=0 OR ft.amount_cents >= $9::bigint)
		  AND ($10::bigint=0 OR ft.amount_cents <= $10::bigint)
		`+where+`
		ORDER BY `+order+`
		LIMIT 500
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FinancialTransaction{}
	for rows.Next() {
		var item FinancialTransaction
		if err := rows.Scan(&item.ID, &item.Type, &item.AmountCents, &item.Date, &item.Category, &item.PaymentMethod, &item.SourceType, &item.SourceName, &item.DestinationType, &item.DestinationName, &item.Description, &item.Notes, &item.Status, &item.CreatedByUserID, &item.CreatedByName, &item.UpdatedByUserID, &item.UpdatedByName, &item.CancelledByID, &item.CancelledAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) FinancialSummary(ctx context.Context, actorID string, admin bool, filters FinancialFilters) (map[string]any, error) {
	ok, err := r.CanViewFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	args := []any{filters.From, filters.To, filters.Status, filters.Type}
	var income, expenses, maxIncome, maxExpense int64
	var count int
	err = r.db.QueryRowContext(ctx, `
		SELECT
		  COALESCE(SUM(CASE WHEN type='entrada' AND status='active' THEN amount_cents ELSE 0 END),0),
		  COALESCE(SUM(CASE WHEN type='saida' AND status='active' THEN amount_cents ELSE 0 END),0),
		  COUNT(*),
		  COALESCE(MAX(CASE WHEN type='entrada' AND status='active' THEN amount_cents END),0),
		  COALESCE(MAX(CASE WHEN type='saida' AND status='active' THEN amount_cents END),0)
		FROM financial_transactions
		WHERE ($1='' OR transaction_date >= $1::date)
		  AND ($2='' OR transaction_date <= $2::date)
		  AND ($3='' OR status=$3)
		  AND ($4='' OR type=$4)
	`, args...).Scan(&income, &expenses, &count, &maxIncome, &maxExpense)
	if err != nil {
		return nil, err
	}
	var salesGross, salesCost, salesProfit int64
	var salesCount, salesQuantity int
	if err := r.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(gross_amount_cents),0), COALESCE(SUM(total_cost_cents),0), COALESCE(SUM(profit_cents),0),
		       COUNT(*), COALESCE(SUM(quantity),0)
		FROM sales
		WHERE status='active'
		  AND ($1='' OR created_at::date >= $1::date)
		  AND ($2='' OR created_at::date <= $2::date)
	`, filters.From, filters.To).Scan(&salesGross, &salesCost, &salesProfit, &salesCount, &salesQuantity); err != nil {
		return nil, err
	}
	return map[string]any{
		"total_income_cents": income,
		"total_expense_cents": expenses,
		"balance_cents": income - expenses,
		"transactions_count": count,
		"largest_income_cents": maxIncome,
		"largest_expense_cents": maxExpense,
		"sales_gross_cents": salesGross,
		"sales_cost_cents": salesCost,
		"sales_profit_cents": salesProfit,
		"sales_count": salesCount,
		"sales_quantity": salesQuantity,
	}, nil
}

func (r *Repository) FinancialGroupedReport(ctx context.Context, actorID string, admin bool, filters FinancialFilters, groupBy string) ([]FinancialReportGroup, error) {
	ok, err := r.CanViewFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	column := "payment_method"
	switch groupBy {
	case "source":
		column = "source_type"
		filters.Type = "entrada"
	case "destination":
		column = "destination_type"
		filters.Type = "saida"
	case "category":
		column = "category"
	case "payment_method":
		column = "payment_method"
	default:
		return nil, ErrInvalidInput
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT COALESCE(`+column+`,''), COALESCE(`+column+`,''), COALESCE(SUM(amount_cents),0), COUNT(*)
		FROM financial_transactions
		WHERE status='active'
		  AND ($1='' OR type=$1)
		  AND ($2='' OR transaction_date >= $2::date)
		  AND ($3='' OR transaction_date <= $3::date)
		GROUP BY `+column+`
		ORDER BY SUM(amount_cents) DESC
	`, filters.Type, filters.From, filters.To)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FinancialReportGroup{}
	for rows.Next() {
		var item FinancialReportGroup
		if err := rows.Scan(&item.Key, &item.Label, &item.TotalCents, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) FinancialMonthlyReport(ctx context.Context, actorID string, admin bool, filters FinancialFilters) ([]FinancialReportGroup, error) {
	ok, err := r.CanViewFinance(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT to_char(date_trunc('month', transaction_date), 'YYYY-MM') AS month,
		       COALESCE(SUM(CASE WHEN type='entrada' THEN amount_cents ELSE 0 END),0),
		       COALESCE(SUM(CASE WHEN type='saida' THEN amount_cents ELSE 0 END),0),
		       COUNT(*)
		FROM financial_transactions
		WHERE status='active'
		  AND ($1='' OR transaction_date >= $1::date)
		  AND ($2='' OR transaction_date <= $2::date)
		GROUP BY date_trunc('month', transaction_date)
		ORDER BY date_trunc('month', transaction_date)
	`, filters.From, filters.To)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FinancialReportGroup{}
	for rows.Next() {
		var item FinancialReportGroup
		if err := rows.Scan(&item.Month, &item.IncomeCents, &item.ExpenseCents, &item.Count); err != nil {
			return nil, err
		}
		item.Key = item.Month
		item.Label = item.Month
		item.BalanceCents = item.IncomeCents - item.ExpenseCents
		out = append(out, item)
	}
	return out, rows.Err()
}
