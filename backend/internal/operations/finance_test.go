package operations

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func financialTransactionRows(transactionID, actorID, actorName string, amountCents int64, date, now time.Time) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "type", "amount_cents", "transaction_date", "category", "payment_method",
		"source_type", "source_name", "destination_type", "destination_name", "description", "notes", "status",
		"created_by_user_id", "created_by_name", "updated_by_user_id", "updated_by_name", "cancelled_by_user_id",
		"cancelled_at", "created_at", "updated_at",
	}).AddRow(
		transactionID, "entrada", amountCents, date, "Patrocínio", "pix", "patrocinio", "Empresa A", "", "",
		"Apoio financeiro", "", "active", actorID, actorName, actorID, actorName, nil, nil, now, now,
	)
}

func TestCreateFinancialTransactionAllowsManagementAreaMember(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	managementUserID := "11111111-1111-1111-1111-111111111111"
	transactionID := "22222222-2222-2222-2222-222222222222"
	date := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`SELECT EXISTS \(\s+SELECT 1\s+FROM users u\s+LEFT JOIN user_area_assignments`).
		WithArgs(managementUserID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`INSERT INTO financial_transactions`).
		WithArgs("entrada", int64(12345), date, "Patrocínio", "pix", "patrocinio", "Empresa A", "", "", "Apoio financeiro", "", managementUserID).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(transactionID))
	mock.ExpectExec(`INSERT INTO audit_logs`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT ft.id::text, ft.type, ft.amount_cents`).
		WithArgs("", "", "", "", "", "", "", "", int64(0), int64(0), transactionID).
		WillReturnRows(financialTransactionRows(transactionID, managementUserID, "Membro Gestão", int64(12345), date, now))

	item, err := repo.CreateFinancialTransaction(ctx, managementUserID, false, FinancialTransactionInput{
		Type: "entrada", AmountCents: 12345, Date: date, Category: "Patrocínio", PaymentMethod: "pix",
		SourceType: "patrocinio", SourceName: "Empresa A", Description: "Apoio financeiro",
	})
	if err != nil {
		t.Fatalf("CreateFinancialTransaction returned error: %v", err)
	}
	if item.ID != transactionID || item.AmountCents != 12345 {
		t.Fatalf("unexpected transaction: %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreateFinancialTransactionAllowsAdmin(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	adminID := "00000000-0000-0000-0000-000000000000"
	transactionID := "22222222-2222-2222-2222-222222222222"
	date := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`INSERT INTO financial_transactions`).
		WithArgs("entrada", int64(12345), date, "Patrocínio", "pix", "patrocinio", "Empresa A", "", "", "Apoio financeiro", "", adminID).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(transactionID))
	mock.ExpectExec(`INSERT INTO audit_logs`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(`SELECT ft.id::text, ft.type, ft.amount_cents`).
		WithArgs("", "", "", "", "", "", "", "", int64(0), int64(0), transactionID).
		WillReturnRows(financialTransactionRows(transactionID, adminID, "Admin", int64(12345), date, now))

	item, err := repo.CreateFinancialTransaction(ctx, adminID, true, FinancialTransactionInput{
		Type: "entrada", AmountCents: 12345, Date: date, Category: "Patrocínio", PaymentMethod: "pix",
		SourceType: "patrocinio", SourceName: "Empresa A", Description: "Apoio financeiro",
	})
	if err != nil {
		t.Fatalf("CreateFinancialTransaction returned error: %v", err)
	}
	if item.ID != transactionID || item.AmountCents != 12345 {
		t.Fatalf("unexpected transaction: %+v", item)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreateFinancialTransactionRejectsAreaManagerOutsideManagementArea(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	actorID := "11111111-1111-1111-1111-111111111111"

	mock.ExpectQuery(`SELECT EXISTS \(\s+SELECT 1\s+FROM users u\s+LEFT JOIN user_area_assignments`).
		WithArgs(actorID).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	_, err = repo.CreateFinancialTransaction(ctx, actorID, false, FinancialTransactionInput{
		Type: "entrada", AmountCents: 100, Date: time.Now(), Category: "Doação", PaymentMethod: "pix",
		SourceType: "doacao", SourceName: "Doador", Description: "Doação",
	})
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestFinancialSummaryUsesIntegerCents(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	actorID := "11111111-1111-1111-1111-111111111111"

	mock.ExpectQuery(`SELECT\s+COALESCE\(SUM\(CASE WHEN type='entrada'`).
		WithArgs("", "", "active", "").
		WillReturnRows(sqlmock.NewRows([]string{"income", "expenses", "count", "max_income", "max_expense"}).
			AddRow(int64(10001), int64(3334), 3, int64(10001), int64(3334)))
	mock.ExpectQuery(`SELECT COALESCE\(SUM\(gross_amount_cents\),0\)`).
		WithArgs("", "").
		WillReturnRows(sqlmock.NewRows([]string{"gross", "cost", "profit", "count", "quantity"}).
			AddRow(int64(3000), int64(1200), int64(1800), 1, 10))

	data, err := repo.FinancialSummary(ctx, actorID, false, FinancialFilters{Status: "active"})
	if err != nil {
		t.Fatalf("FinancialSummary returned error: %v", err)
	}
	if data["balance_cents"] != int64(6667) {
		t.Fatalf("unexpected balance: %#v", data)
	}
	if data["sales_profit_cents"] != int64(1800) {
		t.Fatalf("unexpected sales profit: %#v", data)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestListFinancialTransactionsAllowsCommonMember(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()
	actorID := "11111111-1111-1111-1111-111111111111"
	transactionID := "22222222-2222-2222-2222-222222222222"
	date := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`SELECT ft.id::text, ft.type, ft.amount_cents`).
		WithArgs("", "", "", "", "", "", "", "active", int64(0), int64(0)).
		WillReturnRows(financialTransactionRows(transactionID, actorID, "Membro", int64(12345), date, now))

	items, err := repo.ListFinancialTransactions(ctx, actorID, false, FinancialFilters{Status: "active"})
	if err != nil {
		t.Fatalf("ListFinancialTransactions returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != transactionID {
		t.Fatalf("unexpected items: %+v", items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestFinancialSummaryRejectsAnonymousActor(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	_, err = repo.FinancialSummary(context.Background(), "", false, FinancialFilters{Status: "active"})
	if err != ErrForbidden {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
