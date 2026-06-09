import { fireEvent, render, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { FinancePage } from "../FinancePage";
import { type FinancialTransaction, listFinancialTransactions } from "../../../lib/api";

const authMock = vi.hoisted(() => ({
  auth: { kind: "user", status: "ready", user: { full_name: "Membro" } },
  permissions: { canAccessAllAreas: false },
}));

vi.mock("recharts", () => ({
  Bar: () => null,
  BarChart: ({ children }: { children: ReactNode }) => <div>{children}</div>,
  CartesianGrid: () => null,
  ResponsiveContainer: ({ children }: { children: ReactNode }) => <div>{children}</div>,
  Tooltip: () => null,
  XAxis: () => null,
  YAxis: () => null,
}));

vi.mock("../../../layouts/AdminLayout", () => ({
  AdminLayout: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}));

vi.mock("../../../layouts/DashboardLayout", () => ({
  DashboardLayout: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}));

vi.mock("../../../lib/auth", () => ({
  useAuth: () => authMock.auth,
  usePermissions: () => authMock.permissions,
}));

vi.mock("../../../lib/api", () => ({
  cancelFinancialTransaction: vi.fn(),
  createFinancialTransaction: vi.fn(),
  financialExportURL: vi.fn().mockReturnValue("/api/v1/financeiro/relatorios/export.csv"),
  financialExpenseReport: vi.fn().mockResolvedValue({ groups: [] }),
  financialIncomeReport: vi.fn().mockResolvedValue({ groups: [] }),
  financialMonthlyReport: vi.fn().mockResolvedValue({ items: [] }),
  financialPaymentMethodsReport: vi.fn().mockResolvedValue({ items: [] }),
  financialSummary: vi.fn().mockResolvedValue({
    total_income_cents: 10000,
    total_expense_cents: 2500,
    balance_cents: 7500,
    transactions_count: 1,
    largest_income_cents: 10000,
    largest_expense_cents: 2500,
  }),
  listFinancialTransactions: vi.fn(),
  updateFinancialTransaction: vi.fn(),
}));

const transaction: FinancialTransaction = {
  id: "22222222-2222-2222-2222-222222222222",
  type: "entrada",
  amount_cents: 10000,
  date: "2026-06-01",
  category: "Patrocínio",
  payment_method: "pix",
  source_type: "patrocinio",
  source_name: "Empresa A",
  description: "Apoio financeiro",
  notes: "",
  status: "active",
  created_at: "2026-06-01T12:00:00Z",
  updated_at: "2026-06-01T12:00:00Z",
};

describe("FinancePage", () => {
  beforeEach(() => {
    authMock.auth = { kind: "user", status: "ready", user: { full_name: "Membro" } };
    authMock.permissions = { canAccessAllAreas: false };
    vi.mocked(listFinancialTransactions).mockResolvedValue({ items: [transaction] });
  });

  it("renders transparency mode without mutation actions for a regular member", async () => {
    render(<FinancePage />);

    expect(await screen.findByText("Apoio financeiro")).toBeInTheDocument();
    expect(screen.getByText(/Consulta de transparência/)).toBeInTheDocument();
    expect(screen.getByText("Exportar CSV")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Nova movimentação" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByText("Apoio financeiro"));

    expect(screen.getByText("Detalhes da movimentação")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Editar" })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Cancelar movimentação" })).not.toBeInTheDocument();
  });

  it("shows mutation actions for management finance access", async () => {
    authMock.permissions = { canAccessAllAreas: true };

    render(<FinancePage />);

    expect(await screen.findByText("Apoio financeiro")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Nova movimentação" })).toBeInTheDocument();

    fireEvent.click(screen.getByText("Apoio financeiro"));

    expect(screen.getByRole("button", { name: "Editar" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Cancelar movimentação" })).toBeInTheDocument();
  });
});
