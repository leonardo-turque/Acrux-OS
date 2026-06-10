package operations

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"
)

type Product struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	SalePriceCents      int64     `json:"sale_price_cents"`
	CostPriceCents      int64     `json:"cost_price_cents"`
	MinimumSaleQuantity int       `json:"minimum_sale_quantity"`
	Status              string    `json:"status"`
	CreatedByUserID     string    `json:"created_by_user_id"`
	CreatedByName       string    `json:"created_by_name"`
	UpdatedByUserID     string    `json:"updated_by_user_id"`
	UpdatedByName       string    `json:"updated_by_name"`
	CreatedAt           time.Time `json:"-"`
	UpdatedAt           time.Time `json:"-"`
}

func (p Product) MarshalJSON() ([]byte, error) {
	unitProfit := p.SalePriceCents - p.CostPriceCents
	return json.Marshal(struct {
		ID                         string `json:"id"`
		Name                       string `json:"name"`
		Description                string `json:"description"`
		SalePriceCents             int64  `json:"sale_price_cents"`
		CostPriceCents             int64  `json:"cost_price_cents"`
		MinimumSaleQuantity        int    `json:"minimum_sale_quantity"`
		UnitProfitCents            int64  `json:"unit_profit_cents"`
		MinimumSaleRevenueCents    int64  `json:"minimum_sale_revenue_cents"`
		MinimumSaleCostCents       int64  `json:"minimum_sale_cost_cents"`
		MinimumSaleProfitCents     int64  `json:"minimum_sale_profit_cents"`
		Status                     string `json:"status"`
		CreatedByUserID            string `json:"created_by_user_id"`
		CreatedByName              string `json:"created_by_name"`
		UpdatedByUserID            string `json:"updated_by_user_id"`
		UpdatedByName              string `json:"updated_by_name"`
		CreatedAt                  string `json:"created_at"`
		UpdatedAt                  string `json:"updated_at"`
	}{
		ID: p.ID, Name: p.Name, Description: p.Description, SalePriceCents: p.SalePriceCents,
		CostPriceCents: p.CostPriceCents, MinimumSaleQuantity: p.MinimumSaleQuantity,
		UnitProfitCents: unitProfit, MinimumSaleRevenueCents: p.SalePriceCents * int64(p.MinimumSaleQuantity),
		MinimumSaleCostCents: p.CostPriceCents * int64(p.MinimumSaleQuantity),
		MinimumSaleProfitCents: unitProfit * int64(p.MinimumSaleQuantity), Status: p.Status,
		CreatedByUserID: p.CreatedByUserID, CreatedByName: p.CreatedByName,
		UpdatedByUserID: p.UpdatedByUserID, UpdatedByName: p.UpdatedByName,
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

type ProductInput struct {
	Name                string
	Description         string
	SalePriceCents      int64
	CostPriceCents      int64
	MinimumSaleQuantity int
	Status              string
}

type ProductFilters struct {
	Status string
	Search string
	Active bool
}

type Sale struct {
	ID                     string         `json:"id"`
	ProductID              string         `json:"product_id"`
	ProductName            string         `json:"product_name"`
	Quantity               int            `json:"quantity"`
	UnitSalePriceCents     int64          `json:"unit_sale_price_cents"`
	UnitCostPriceCents     int64          `json:"unit_cost_price_cents"`
	GrossAmountCents       int64          `json:"gross_amount_cents"`
	TotalCostCents         int64          `json:"total_cost_cents"`
	ProfitCents            int64          `json:"profit_cents"`
	PaymentMethod          string         `json:"payment_method"`
	BuyerName              string         `json:"buyer_name"`
	Notes                  string         `json:"notes"`
	FinancialTransactionID sql.NullString `json:"-"`
	CreatedByUserID        string         `json:"created_by_user_id"`
	CreatedByName          string         `json:"created_by_name"`
	UpdatedByUserID        string         `json:"updated_by_user_id"`
	UpdatedByName          string         `json:"updated_by_name"`
	Status                 string         `json:"status"`
	CreatedAt              time.Time      `json:"-"`
	UpdatedAt              time.Time      `json:"-"`
	CancelledAt            sql.NullTime   `json:"-"`
}

func (s Sale) MarshalJSON() ([]byte, error) {
	var financialTransactionID any
	if s.FinancialTransactionID.Valid {
		financialTransactionID = s.FinancialTransactionID.String
	}
	var cancelledAt any
	if s.CancelledAt.Valid {
		cancelledAt = s.CancelledAt.Time.UTC().Format(time.RFC3339)
	}
	return json.Marshal(struct {
		ID                     string `json:"id"`
		ProductID              string `json:"product_id"`
		ProductName            string `json:"product_name"`
		Quantity               int    `json:"quantity"`
		UnitSalePriceCents     int64  `json:"unit_sale_price_cents"`
		UnitCostPriceCents     int64  `json:"unit_cost_price_cents"`
		GrossAmountCents       int64  `json:"gross_amount_cents"`
		TotalCostCents         int64  `json:"total_cost_cents"`
		ProfitCents            int64  `json:"profit_cents"`
		PaymentMethod          string `json:"payment_method"`
		BuyerName              string `json:"buyer_name"`
		Notes                  string `json:"notes"`
		FinancialTransactionID any    `json:"financial_transaction_id"`
		CreatedByUserID        string `json:"created_by_user_id"`
		CreatedByName          string `json:"created_by_name"`
		UpdatedByUserID        string `json:"updated_by_user_id"`
		UpdatedByName          string `json:"updated_by_name"`
		Status                 string `json:"status"`
		CreatedAt              string `json:"created_at"`
		UpdatedAt              string `json:"updated_at"`
		CancelledAt            any    `json:"cancelled_at"`
	}{
		ID: s.ID, ProductID: s.ProductID, ProductName: s.ProductName, Quantity: s.Quantity,
		UnitSalePriceCents: s.UnitSalePriceCents, UnitCostPriceCents: s.UnitCostPriceCents,
		GrossAmountCents: s.GrossAmountCents, TotalCostCents: s.TotalCostCents, ProfitCents: s.ProfitCents,
		PaymentMethod: s.PaymentMethod, BuyerName: s.BuyerName, Notes: s.Notes,
		FinancialTransactionID: financialTransactionID, CreatedByUserID: s.CreatedByUserID, CreatedByName: s.CreatedByName,
		UpdatedByUserID: s.UpdatedByUserID, UpdatedByName: s.UpdatedByName, Status: s.Status,
		CreatedAt: s.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: s.UpdatedAt.UTC().Format(time.RFC3339), CancelledAt: cancelledAt,
	})
}

type SaleInput struct {
	ProductID     string
	Quantity      int
	PaymentMethod string
	BuyerName     string
	Notes         string
	Date          time.Time
}

type SaleFilters struct {
	Status, ProductID, From, To string
}

type ProductSalesReport struct {
	ProductID          string  `json:"product_id"`
	ProductName        string  `json:"product_name"`
	QuantitySold       int     `json:"quantity_sold"`
	GrossAmountCents   int64   `json:"gross_amount_cents"`
	TotalCostCents     int64   `json:"total_cost_cents"`
	ProfitCents        int64   `json:"profit_cents"`
	SalesCount         int     `json:"sales_count"`
	AverageTicketCents int64   `json:"average_ticket_cents"`
	MarginPercent      float64 `json:"margin_percent"`
}

func normalizeProductInput(in ProductInput) ProductInput {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Status = strings.TrimSpace(strings.ToLower(in.Status))
	if in.Status == "" {
		in.Status = "active"
	}
	return in
}

func validateProductInput(in ProductInput) error {
	if in.Name == "" || in.SalePriceCents <= 0 || in.CostPriceCents < 0 || in.MinimumSaleQuantity <= 0 {
		return ErrInvalidInput
	}
	if in.Status != "active" && in.Status != "inactive" {
		return ErrInvalidInput
	}
	return nil
}

func (r *Repository) CanViewProducts(ctx context.Context, actorID string, admin bool) (bool, error) {
	return r.CanViewFinance(ctx, actorID, admin)
}

func (r *Repository) CanManageProducts(ctx context.Context, actorID string, admin bool) (bool, error) {
	return r.CanManageFinance(ctx, actorID, admin)
}

func (r *Repository) CanViewSales(ctx context.Context, actorID string, admin bool) (bool, error) {
	return r.CanViewFinance(ctx, actorID, admin)
}

func (r *Repository) CanManageSales(ctx context.Context, actorID string, admin bool) (bool, error) {
	return r.CanManageFinance(ctx, actorID, admin)
}

func (r *Repository) CreateProduct(ctx context.Context, actorID string, admin bool, in ProductInput) (Product, error) {
	ok, err := r.CanManageProducts(ctx, actorID, admin)
	if err != nil || !ok {
		return Product{}, ErrForbidden
	}
	in = normalizeProductInput(in)
	if err := validateProductInput(in); err != nil {
		return Product{}, err
	}
	var id string
	if err := r.db.QueryRowContext(ctx, `
		INSERT INTO products (name, description, sale_price_cents, cost_price_cents, minimum_sale_quantity, status, created_by_user_id, updated_by_user_id)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,'00000000-0000-0000-0000-000000000000')::uuid,NULLIF($7,'00000000-0000-0000-0000-000000000000')::uuid)
		RETURNING id
	`, in.Name, in.Description, in.SalePriceCents, in.CostPriceCents, in.MinimumSaleQuantity, in.Status, actorID).Scan(&id); err != nil {
		return Product{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "product.created", "product", id, "", map[string]any{"name": in.Name})
	return r.GetProduct(ctx, actorID, admin, id)
}

func (r *Repository) UpdateProduct(ctx context.Context, actorID string, admin bool, id string, in ProductInput) (Product, error) {
	ok, err := r.CanManageProducts(ctx, actorID, admin)
	if err != nil || !ok {
		return Product{}, ErrForbidden
	}
	in = normalizeProductInput(in)
	if err := validateProductInput(in); err != nil {
		return Product{}, err
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE products
		SET name=$2, description=$3, sale_price_cents=$4, cost_price_cents=$5, minimum_sale_quantity=$6,
		    status=$7, updated_by_user_id=NULLIF($8,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
		WHERE id=$1
	`, id, in.Name, in.Description, in.SalePriceCents, in.CostPriceCents, in.MinimumSaleQuantity, in.Status, actorID)
	if err != nil {
		return Product{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return Product{}, ErrNotFound
	}
	_ = r.Audit(ctx, "user", actorID, "product.updated", "product", id, "", nil)
	return r.GetProduct(ctx, actorID, admin, id)
}

func (r *Repository) SetProductStatus(ctx context.Context, actorID string, admin bool, id, status string) (Product, error) {
	ok, err := r.CanManageProducts(ctx, actorID, admin)
	if err != nil || !ok {
		return Product{}, ErrForbidden
	}
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "active" && status != "inactive" {
		return Product{}, ErrInvalidInput
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE products
		SET status=$2, updated_by_user_id=NULLIF($3,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
		WHERE id=$1
	`, id, status, actorID)
	if err != nil {
		return Product{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return Product{}, ErrNotFound
	}
	_ = r.Audit(ctx, "user", actorID, "product.status_changed", "product", id, "", map[string]any{"status": status})
	return r.GetProduct(ctx, actorID, admin, id)
}

func (r *Repository) GetProduct(ctx context.Context, actorID string, admin bool, id string) (Product, error) {
	ok, err := r.CanViewProducts(ctx, actorID, admin)
	if err != nil || !ok {
		return Product{}, ErrForbidden
	}
	items, err := r.queryProducts(ctx, ProductFilters{}, "p.id::text=$3", []any{id})
	if err != nil {
		return Product{}, err
	}
	if len(items) == 0 {
		return Product{}, ErrNotFound
	}
	return items[0], nil
}

func (r *Repository) ListProducts(ctx context.Context, actorID string, admin bool, filters ProductFilters) ([]Product, error) {
	ok, err := r.CanViewProducts(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	return r.queryProducts(ctx, filters, "", nil)
}

func (r *Repository) queryProducts(ctx context.Context, filters ProductFilters, extraWhere string, extraArgs []any) ([]Product, error) {
	args := []any{filters.Status, filters.Search}
	args = append(args, extraArgs...)
	where := ""
	if extraWhere != "" {
		where = " AND " + extraWhere
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id::text, p.name, p.description, p.sale_price_cents, p.cost_price_cents, p.minimum_sale_quantity, p.status,
		       COALESCE(p.created_by_user_id::text,''), COALESCE(c.full_name,''), COALESCE(p.updated_by_user_id::text,''), COALESCE(u.full_name,''),
		       p.created_at, p.updated_at
		FROM products p
		LEFT JOIN users c ON c.id=p.created_by_user_id
		LEFT JOIN users u ON u.id=p.updated_by_user_id
		WHERE ($1='' OR p.status=$1)
		  AND ($2='' OR p.name ILIKE '%' || $2 || '%')
		`+where+`
		ORDER BY CASE WHEN p.status='active' THEN 0 ELSE 1 END, p.name ASC
		LIMIT 500
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		var item Product
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.SalePriceCents, &item.CostPriceCents, &item.MinimumSaleQuantity, &item.Status, &item.CreatedByUserID, &item.CreatedByName, &item.UpdatedByUserID, &item.UpdatedByName, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) CreateSale(ctx context.Context, actorID string, admin bool, in SaleInput) (Sale, error) {
	ok, err := r.CanManageSales(ctx, actorID, admin)
	if err != nil || !ok {
		return Sale{}, ErrForbidden
	}
	in.ProductID = strings.TrimSpace(in.ProductID)
	in.PaymentMethod = strings.TrimSpace(strings.ToLower(in.PaymentMethod))
	in.BuyerName = strings.TrimSpace(in.BuyerName)
	in.Notes = strings.TrimSpace(in.Notes)
	if in.ProductID == "" || in.Quantity <= 0 || !validPaymentMethods[in.PaymentMethod] {
		return Sale{}, ErrInvalidInput
	}
	if in.Date.IsZero() {
		in.Date = time.Now()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Sale{}, err
	}
	defer tx.Rollback()

	var product Product
	if err := tx.QueryRowContext(ctx, `
		SELECT id::text, name, description, sale_price_cents, cost_price_cents, minimum_sale_quantity, status, created_at, updated_at
		FROM products
		WHERE id=$1
		FOR UPDATE
	`, in.ProductID).Scan(&product.ID, &product.Name, &product.Description, &product.SalePriceCents, &product.CostPriceCents, &product.MinimumSaleQuantity, &product.Status, &product.CreatedAt, &product.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return Sale{}, ErrNotFound
		}
		return Sale{}, err
	}
	if product.Status != "active" || in.Quantity < product.MinimumSaleQuantity {
		return Sale{}, ErrInvalidInput
	}
	gross := product.SalePriceCents * int64(in.Quantity)
	cost := product.CostPriceCents * int64(in.Quantity)
	profit := gross - cost

	var financialID string
	description := "Venda de " + product.Name
	if in.BuyerName != "" {
		description += " para " + in.BuyerName
	}
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO financial_transactions (
			type, amount_cents, transaction_date, category, payment_method, source_type, source_name,
			description, notes, created_by_user_id, updated_by_user_id
		)
		VALUES ('entrada',$1,$2,'Vendas',$3,'venda',$4,$5,$6,NULLIF($7,'00000000-0000-0000-0000-000000000000')::uuid,NULLIF($7,'00000000-0000-0000-0000-000000000000')::uuid)
		RETURNING id
	`, gross, in.Date, in.PaymentMethod, product.Name, description, in.Notes, actorID).Scan(&financialID); err != nil {
		return Sale{}, err
	}

	var saleID string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO sales (
			product_id, quantity, unit_sale_price_cents, unit_cost_price_cents, gross_amount_cents, total_cost_cents, profit_cents,
			payment_method, buyer_name, notes, financial_transaction_id, created_by_user_id, updated_by_user_id
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NULLIF($12,'00000000-0000-0000-0000-000000000000')::uuid,NULLIF($12,'00000000-0000-0000-0000-000000000000')::uuid)
		RETURNING id
	`, product.ID, in.Quantity, product.SalePriceCents, product.CostPriceCents, gross, cost, profit, in.PaymentMethod, in.BuyerName, in.Notes, financialID, actorID).Scan(&saleID); err != nil {
		return Sale{}, err
	}
	if err := tx.Commit(); err != nil {
		return Sale{}, err
	}
	_ = r.Audit(ctx, "user", actorID, "sale.created", "sale", saleID, "", map[string]any{"product_id": product.ID, "quantity": in.Quantity, "gross_amount_cents": gross})
	return r.GetSale(ctx, actorID, admin, saleID)
}

func (r *Repository) GetSale(ctx context.Context, actorID string, admin bool, id string) (Sale, error) {
	ok, err := r.CanViewSales(ctx, actorID, admin)
	if err != nil || !ok {
		return Sale{}, ErrForbidden
	}
	items, err := r.querySales(ctx, SaleFilters{}, "s.id::text=$5", []any{id})
	if err != nil {
		return Sale{}, err
	}
	if len(items) == 0 {
		return Sale{}, ErrNotFound
	}
	return items[0], nil
}

func (r *Repository) ListSales(ctx context.Context, actorID string, admin bool, filters SaleFilters) ([]Sale, error) {
	ok, err := r.CanViewSales(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	return r.querySales(ctx, filters, "", nil)
}

func (r *Repository) querySales(ctx context.Context, filters SaleFilters, extraWhere string, extraArgs []any) ([]Sale, error) {
	args := []any{filters.Status, filters.ProductID, filters.From, filters.To}
	args = append(args, extraArgs...)
	where := ""
	if extraWhere != "" {
		where = " AND " + extraWhere
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id::text, s.product_id::text, p.name, s.quantity, s.unit_sale_price_cents, s.unit_cost_price_cents,
		       s.gross_amount_cents, s.total_cost_cents, s.profit_cents, s.payment_method, s.buyer_name, s.notes,
		       s.financial_transaction_id::text, COALESCE(s.created_by_user_id::text,''), COALESCE(c.full_name,''),
		       COALESCE(s.updated_by_user_id::text,''), COALESCE(u.full_name,''), s.status, s.created_at, s.updated_at, s.cancelled_at
		FROM sales s
		JOIN products p ON p.id=s.product_id
		LEFT JOIN users c ON c.id=s.created_by_user_id
		LEFT JOIN users u ON u.id=s.updated_by_user_id
		WHERE ($1='' OR s.status=$1)
		  AND ($2='' OR s.product_id::text=$2)
		  AND ($3='' OR s.created_at::date >= $3::date)
		  AND ($4='' OR s.created_at::date <= $4::date)
		`+where+`
		ORDER BY s.created_at DESC
		LIMIT 500
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Sale{}
	for rows.Next() {
		var item Sale
		if err := rows.Scan(&item.ID, &item.ProductID, &item.ProductName, &item.Quantity, &item.UnitSalePriceCents, &item.UnitCostPriceCents, &item.GrossAmountCents, &item.TotalCostCents, &item.ProfitCents, &item.PaymentMethod, &item.BuyerName, &item.Notes, &item.FinancialTransactionID, &item.CreatedByUserID, &item.CreatedByName, &item.UpdatedByUserID, &item.UpdatedByName, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.CancelledAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *Repository) CancelSale(ctx context.Context, actorID string, admin bool, id string) error {
	ok, err := r.CanManageSales(ctx, actorID, admin)
	if err != nil || !ok {
		return ErrForbidden
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var financialID sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT financial_transaction_id::text FROM sales WHERE id=$1 AND status='active' FOR UPDATE`, id).Scan(&financialID); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	if financialID.Valid {
		if _, err := tx.ExecContext(ctx, `
			UPDATE financial_transactions
			SET status='cancelled', cancelled_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid,
			    cancelled_at=NOW(), updated_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
			WHERE id=$1 AND status='active'
		`, financialID.String, actorID); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE sales
		SET status='cancelled', cancelled_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid,
		    cancelled_at=NOW(), updated_by_user_id=NULLIF($2,'00000000-0000-0000-0000-000000000000')::uuid, updated_at=NOW()
		WHERE id=$1 AND status='active'
	`, id, actorID)
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return r.Audit(ctx, "user", actorID, "sale.cancelled", "sale", id, "", nil)
}

func (r *Repository) ProductSalesReport(ctx context.Context, actorID string, admin bool, filters SaleFilters) ([]ProductSalesReport, error) {
	ok, err := r.CanViewSales(ctx, actorID, admin)
	if err != nil || !ok {
		return nil, ErrForbidden
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id::text, p.name, COALESCE(SUM(s.quantity),0)::int, COALESCE(SUM(s.gross_amount_cents),0),
		       COALESCE(SUM(s.total_cost_cents),0), COALESCE(SUM(s.profit_cents),0), COUNT(s.id)::int,
		       COALESCE(AVG(s.gross_amount_cents),0)::bigint
		FROM products p
		JOIN sales s ON s.product_id=p.id
		WHERE s.status='active'
		  AND ($1='' OR s.created_at::date >= $1::date)
		  AND ($2='' OR s.created_at::date <= $2::date)
		  AND ($3='' OR s.product_id::text=$3)
		GROUP BY p.id, p.name
		ORDER BY SUM(s.profit_cents) DESC, p.name ASC
		LIMIT 500
	`, filters.From, filters.To, filters.ProductID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProductSalesReport{}
	for rows.Next() {
		var item ProductSalesReport
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.QuantitySold, &item.GrossAmountCents, &item.TotalCostCents, &item.ProfitCents, &item.SalesCount, &item.AverageTicketCents); err != nil {
			return nil, err
		}
		if item.GrossAmountCents > 0 {
			item.MarginPercent = float64(item.ProfitCents) / float64(item.GrossAmountCents) * 100
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
