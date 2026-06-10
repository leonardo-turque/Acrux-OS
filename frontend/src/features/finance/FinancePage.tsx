import { FormEvent, useEffect, useMemo, useState } from "react";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Alert, Badge, Button, Card, ChartCard, EmptyState, Input, Modal, PageHeader, Select, StatCard, Textarea } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import {
  FinancialReportGroup,
  FinancialSummary,
  FinancialTransaction,
  FinancialTransactionPayload,
  Product,
  cancelFinancialTransaction,
  createSale,
  createFinancialTransaction,
  financialExportURL,
  financialIncomeReport,
  financialExpenseReport,
  financialMonthlyReport,
  financialPaymentMethodsReport,
  financialSummary,
  listFinancialTransactions,
  listProducts,
  updateFinancialTransaction,
} from "../../lib/api";
import { useAuth, usePermissions } from "../../lib/auth";
import { statusLabel, statusTone } from "../../lib/status";

const paymentMethods = [
  ["pix", "Pix"],
  ["dinheiro", "Dinheiro"],
  ["cartao_credito", "Cartão de crédito"],
  ["cartao_debito", "Cartão de débito"],
  ["transferencia_bancaria", "Transferência bancária"],
  ["boleto", "Boleto"],
  ["outro", "Outro"],
] as const;

const incomeSources = [
  ["patrocinio", "Patrocínio"],
  ["doacao", "Doação"],
  ["venda", "Venda"],
  ["evento", "Evento"],
  ["reembolso", "Reembolso"],
  ["contribuicao_membro", "Contribuição de membro"],
  ["outro", "Outro"],
] as const;

const expenseDestinations = [
  ["compra_pecas", "Compra de peças"],
  ["compra_ferramentas", "Compra de ferramentas"],
  ["transporte", "Transporte"],
  ["alimentacao", "Alimentação"],
  ["inscricao", "Inscrição"],
  ["evento", "Evento"],
  ["manutencao", "Manutenção"],
  ["reembolso", "Reembolso"],
  ["outro", "Outro"],
] as const;

type FormState = {
  mode: "manual" | "sale";
  type: "entrada" | "saida";
  amount: string;
  date: string;
  category: string;
  payment_method: string;
  direction_type: string;
  direction_name: string;
  description: string;
  notes: string;
  product_id: string;
  quantity: string;
  buyer_name: string;
};

const emptyForm = (): FormState => ({
  mode: "manual",
  type: "entrada",
  amount: "",
  date: new Date().toISOString().slice(0, 10),
  category: "",
  payment_method: "pix",
  direction_type: "patrocinio",
  direction_name: "",
  description: "",
  notes: "",
  product_id: "",
  quantity: "",
  buyer_name: "",
});

function money(cents = 0) {
  return new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" }).format(cents / 100);
}

function labelFrom(options: readonly (readonly [string, string])[], value?: string) {
  return options.find(([key]) => key === value)?.[1] ?? value ?? "-";
}

function formatDate(value?: string) {
  if (!value) return "-";
  const date = new Date(`${value}T00:00:00`);
  return Number.isNaN(date.getTime()) ? "-" : date.toLocaleDateString("pt-BR");
}

function centsFromBRL(value: string) {
  const normalized = value.replace(/\./g, "").replace(",", ".").replace(/[^\d.]/g, "");
  const number = Number(normalized);
  if (!Number.isFinite(number)) return 0;
  return Math.round(number * 100);
}

function brlFromCents(cents: number) {
  return (cents / 100).toLocaleString("pt-BR", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function monthRange() {
  const now = new Date();
  const from = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().slice(0, 10);
  const to = new Date(now.getFullYear(), now.getMonth() + 1, 0).toISOString().slice(0, 10);
  return { from, to };
}

function buildParams(filters: Record<string, string>) {
  return Object.fromEntries(Object.entries(filters).filter(([, value]) => value.trim() !== ""));
}

export function FinancePage() {
  const auth = useAuth();
  const permissions = usePermissions();
  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;
  const canManageFinance = permissions.canAccessAllAreas;
  const [items, setItems] = useState<FinancialTransaction[]>([]);
  const [summary, setSummary] = useState<FinancialSummary | null>(null);
  const [monthlySummary, setMonthlySummary] = useState<FinancialSummary | null>(null);
  const [monthly, setMonthly] = useState<FinancialReportGroup[]>([]);
  const [payments, setPayments] = useState<FinancialReportGroup[]>([]);
  const [incomeGroups, setIncomeGroups] = useState<FinancialReportGroup[]>([]);
  const [expenseGroups, setExpenseGroups] = useState<FinancialReportGroup[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [filters, setFilters] = useState({ type: "", from: "", to: "", category: "", payment_method: "", status: "active", sort: "" });
  const [form, setForm] = useState<FormState>(emptyForm);
  const [editing, setEditing] = useState<FinancialTransaction | null>(null);
  const [details, setDetails] = useState<FinancialTransaction | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const params = useMemo(() => buildParams(filters), [filters]);

  async function load() {
    setLoading(true);
    try {
      const month = monthRange();
      const [list, sum, monthSum, monthReport, paymentReport, incomeReport, expenseReport, productList] = await Promise.all([
        listFinancialTransactions(params),
        financialSummary(params),
        financialSummary(month),
        financialMonthlyReport({ status: "active" }),
        financialPaymentMethodsReport(params),
        financialIncomeReport(params),
        financialExpenseReport(params),
        listProducts({ status: "active" }),
      ]);
      setItems(list.items ?? []);
      setSummary(sum);
      setMonthlySummary(monthSum);
      setMonthly(monthReport.items ?? []);
      setPayments(paymentReport.items ?? []);
      setIncomeGroups(incomeReport.groups ?? []);
      setExpenseGroups(expenseReport.groups ?? []);
      setProducts(productList.items ?? []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao carregar financeiro");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(); }, [params]);

  function openCreate() {
    if (!canManageFinance) {
      setError("Apenas Admin ou membros da área Gestão podem administrar registros financeiros.");
      return;
    }
    setEditing(null);
    setForm(emptyForm());
    setFormOpen(true);
    setError(null);
  }

  function openEdit(item: FinancialTransaction) {
    if (!canManageFinance) {
      setError("Apenas Admin ou membros da área Gestão podem administrar registros financeiros.");
      return;
    }
    setEditing(item);
    setForm({
      mode: "manual",
      type: item.type,
      amount: brlFromCents(item.amount_cents),
      date: item.date,
      category: item.category,
      payment_method: item.payment_method,
      direction_type: item.type === "entrada" ? item.source_type || "patrocinio" : item.destination_type || "compra_pecas",
      direction_name: item.type === "entrada" ? item.source_name || "" : item.destination_name || "",
      description: item.description,
      notes: item.notes ?? "",
      product_id: "",
      quantity: "",
      buyer_name: "",
    });
    setFormOpen(true);
    setDetails(null);
    setError(null);
  }

  function payloadFromForm(): FinancialTransactionPayload | null {
    const amount = centsFromBRL(form.amount);
    if (amount <= 0) {
      setError("Informe um valor maior que zero.");
      return null;
    }
    if (!form.date || !form.category.trim() || !form.direction_name.trim() || !form.description.trim()) {
      setError("Preencha data, categoria, origem/destino, nome e descrição.");
      return null;
    }
    return {
      type: form.type,
      amount_cents: amount,
      date: form.date,
      category: form.category.trim(),
      payment_method: form.payment_method,
      source_type: form.type === "entrada" ? form.direction_type : undefined,
      source_name: form.type === "entrada" ? form.direction_name.trim() : undefined,
      destination_type: form.type === "saida" ? form.direction_type : undefined,
      destination_name: form.type === "saida" ? form.direction_name.trim() : undefined,
      description: form.description.trim(),
      notes: form.notes.trim(),
    };
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (!canManageFinance) {
      setError("Apenas Admin ou membros da área Gestão podem administrar registros financeiros.");
      return;
    }
    if (!editing && form.mode === "sale") {
      const product = products.find((item) => item.id === form.product_id);
      const quantity = Number.parseInt(form.quantity, 10);
      if (!product || !Number.isFinite(quantity) || quantity < product.minimum_sale_quantity) {
        setError("Escolha um produto ativo e informe uma quantidade igual ou maior que a mínima.");
        return;
      }
      await createSale({
        product_id: product.id,
        quantity,
        payment_method: form.payment_method,
        buyer_name: form.buyer_name.trim(),
        notes: form.notes.trim(),
        date: form.date,
      });
      setMessage("Venda registrada e vinculada ao financeiro.");
      setFormOpen(false);
      await load();
      return;
    }
    const payload = payloadFromForm();
    if (!payload) return;
    if (editing) {
      await updateFinancialTransaction(editing.id, payload);
      setMessage("Movimentação atualizada.");
    } else {
      await createFinancialTransaction(payload);
      setMessage("Movimentação criada.");
    }
    setFormOpen(false);
    setEditing(null);
    await load();
  }

  async function cancel(item: FinancialTransaction) {
    if (!canManageFinance) {
      setError("Apenas Admin ou membros da área Gestão podem administrar registros financeiros.");
      return;
    }
    if (!window.confirm("Cancelar esta movimentação financeira?")) return;
    await cancelFinancialTransaction(item.id);
    setMessage("Movimentação cancelada.");
    setDetails(null);
    await load();
  }

  const chartData = monthly.map((item) => ({
    month: item.month ?? item.label,
    entradas: (item.income_cents ?? 0) / 100,
    saidas: (item.expense_cents ?? 0) / 100,
    saldo: (item.balance_cents ?? 0) / 100,
  }));
  const selectedProduct = products.find((item) => item.id === form.product_id);
  const saleQuantity = Number.parseInt(form.quantity, 10) || 0;
  const saleGross = selectedProduct ? selectedProduct.sale_price_cents * saleQuantity : 0;
  const saleCost = selectedProduct ? selectedProduct.cost_price_cents * saleQuantity : 0;
  const saleProfit = saleGross - saleCost;

  return (
    <Layout>
      <PageHeader
        eyebrow="Financeiro"
        title="Caixa e movimentações"
        subtitle="Entradas, saídas, filtros, relatórios e histórico financeiro da equipe."
        action={<><a href={financialExportURL(params)}><Button variant="outline">Exportar CSV</Button></a>{canManageFinance ? <Button onClick={openCreate}>Nova movimentação</Button> : null}</>}
      />
      {!canManageFinance ? <Alert tone="info">Consulta de transparência: você pode visualizar o financeiro, mas apenas Admin ou a área Gestão administra os registros.</Alert> : null}
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}

      <section className="metric-grid">
        <StatCard label="Saldo atual" value={money(summary?.balance_cents ?? 0)} />
        <StatCard label="Entradas do mês" value={money(monthlySummary?.total_income_cents ?? 0)} />
        <StatCard label="Saídas do mês" value={money(monthlySummary?.total_expense_cents ?? 0)} />
        <StatCard label="Saldo do mês" value={money(monthlySummary?.balance_cents ?? 0)} />
        <StatCard label="Lucro em vendas" value={money(summary?.sales_profit_cents ?? 0)} />
        <StatCard label="Itens vendidos" value={summary?.sales_quantity ?? 0} />
      </section>

      <Card>
        <div className="finance-filter-grid">
          <Select label="Tipo" value={filters.type} onChange={(event) => setFilters({ ...filters, type: event.target.value })}>
            <option value="">Todos</option>
            <option value="entrada">Entradas</option>
            <option value="saida">Saídas</option>
          </Select>
          <Input label="De" type="date" value={filters.from} onChange={(event) => setFilters({ ...filters, from: event.target.value })} />
          <Input label="Até" type="date" value={filters.to} onChange={(event) => setFilters({ ...filters, to: event.target.value })} />
          <Input label="Categoria" value={filters.category} onChange={(event) => setFilters({ ...filters, category: event.target.value })} />
          <Select label="Forma de pagamento" value={filters.payment_method} onChange={(event) => setFilters({ ...filters, payment_method: event.target.value })}>
            <option value="">Todas</option>
            {paymentMethods.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </Select>
          <Select label="Status" value={filters.status} onChange={(event) => setFilters({ ...filters, status: event.target.value })}>
            <option value="">Todos</option>
            <option value="active">Ativas</option>
            <option value="cancelled">Canceladas</option>
          </Select>
          <Select label="Ordenação" value={filters.sort} onChange={(event) => setFilters({ ...filters, sort: event.target.value })}>
            <option value="">Mais recentes</option>
            <option value="date_asc">Data crescente</option>
            <option value="amount_desc">Maior valor</option>
            <option value="amount_asc">Menor valor</option>
            <option value="type">Tipo</option>
          </Select>
          <Button variant="outline" onClick={() => setFilters({ type: "", from: "", to: "", category: "", payment_method: "", status: "active", sort: "" })}>Limpar filtros</Button>
        </div>
      </Card>

      <section className="finance-grid">
        <ChartCard title="Entradas e saídas por mês">
          {chartData.length === 0 ? <EmptyState title="Sem dados mensais" text="Os gráficos serão preenchidos com as primeiras movimentações." /> : (
            <div style={{ width: "100%", height: 300 }}>
              <ResponsiveContainer>
                <BarChart data={chartData}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#d9e2ec" />
                  <XAxis dataKey="month" tick={{ fontSize: 12 }} />
                  <YAxis />
                  <Tooltip formatter={(value) => money(Math.round(Number(value) * 100))} />
                  <Bar dataKey="entradas" fill="#15803d" radius={[6, 6, 0, 0]} />
                  <Bar dataKey="saidas" fill="#b42318" radius={[6, 6, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </ChartCard>
        <ChartCard title="Formas de pagamento">
          <div className="chart-list">
            {payments.length === 0 ? <EmptyState title="Sem formas de pagamento" text="Nenhuma movimentação encontrada nos filtros atuais." /> : payments.map((item) => (
              <div className="chart-row" key={item.key}><span>{labelFrom(paymentMethods, item.key)}</span><strong>{money(item.total_cents ?? 0)}</strong></div>
            ))}
          </div>
        </ChartCard>
      </section>

      <section className="finance-grid">
        <ChartCard title="Entradas por origem">
          <div className="chart-list">
            {incomeGroups.length === 0 ? <EmptyState title="Sem entradas" text="Entradas agrupadas por origem aparecerão aqui." /> : incomeGroups.map((item) => (
              <div className="chart-row" key={item.key}><span>{labelFrom(incomeSources, item.key)}</span><strong>{money(item.total_cents ?? 0)}</strong></div>
            ))}
          </div>
        </ChartCard>
        <ChartCard title="Saídas por destino">
          <div className="chart-list">
            {expenseGroups.length === 0 ? <EmptyState title="Sem saídas" text="Saídas agrupadas por destino aparecerão aqui." /> : expenseGroups.map((item) => (
              <div className="chart-row" key={item.key}><span>{labelFrom(expenseDestinations, item.key)}</span><strong>{money(item.total_cents ?? 0)}</strong></div>
            ))}
          </div>
        </ChartCard>
      </section>

      <Card>
        <h3>Últimas movimentações</h3>
        <div className="table-list">
          {loading ? <p className="text-muted">Carregando movimentações...</p> : null}
          {!loading && items.length === 0 ? <EmptyState title="Nenhuma movimentação" text={canManageFinance ? "Crie a primeira entrada ou saída para iniciar o controle financeiro." : "Movimentações financeiras aparecerão aqui quando a área Gestão registrar entradas ou saídas."} action={canManageFinance ? <Button onClick={openCreate}>Nova movimentação</Button> : undefined} /> : items.map((item) => (
            <button type="button" className="table-row clickable-row finance-row" key={item.id} onClick={() => setDetails(item)}>
              <span><strong>{item.description}</strong><small>{formatDate(item.date)}</small></span>
              <span>{item.type === "entrada" ? "Entrada" : "Saída"}</span>
              <span>{item.category}</span>
              <span>{labelFrom(paymentMethods, item.payment_method)}</span>
              <strong className={item.type === "entrada" ? "success-text" : "error-text"}>{money(item.amount_cents)}</strong>
              <Badge tone={statusTone(item.status)}>{statusLabel(item.status)}</Badge>
            </button>
          ))}
        </div>
      </Card>

      {formOpen ? (
        <Modal title={editing ? "Editar movimentação" : "Nova movimentação"} onClose={() => setFormOpen(false)} size="lg">
          <form className="form-stack two-col" onSubmit={submit}>
            {!editing ? (
              <Select label="Modo de registro" value={form.mode} onChange={(event) => setForm({ ...form, mode: event.target.value as FormState["mode"], type: "entrada" })}>
                <option value="manual">Entrada ou saída manual</option>
                <option value="sale">Venda de produto</option>
              </Select>
            ) : null}
            {form.mode === "sale" && !editing ? (
              <>
                <Select label="Produto" value={form.product_id} onChange={(event) => {
                  const product = products.find((item) => item.id === event.target.value);
                  setForm({ ...form, product_id: event.target.value, quantity: product ? String(product.minimum_sale_quantity) : form.quantity });
                }} required>
                  <option value="">Selecione</option>
                  {products.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                </Select>
                <Input label="Quantidade vendida" type="number" min={selectedProduct?.minimum_sale_quantity ?? 1} value={form.quantity} onChange={(event) => setForm({ ...form, quantity: event.target.value })} required />
                <Select label="Forma de pagamento" value={form.payment_method} onChange={(event) => setForm({ ...form, payment_method: event.target.value })} required>
                  {paymentMethods.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                </Select>
                <Input label="Comprador (opcional)" value={form.buyer_name} onChange={(event) => setForm({ ...form, buyer_name: event.target.value })} />
                <Input label="Data" type="date" value={form.date} onChange={(event) => setForm({ ...form, date: event.target.value })} required />
                <Textarea label="Observações" value={form.notes} onChange={(event) => setForm({ ...form, notes: event.target.value })} />
                <div className="detail-grid">
                  <p><strong>Venda por unidade</strong><span>{money(selectedProduct?.sale_price_cents ?? 0)}</span></p>
                  <p><strong>Custo por unidade</strong><span>{money(selectedProduct?.cost_price_cents ?? 0)}</span></p>
                  <p><strong>Quantidade mínima</strong><span>{selectedProduct?.minimum_sale_quantity ?? "-"}</span></p>
                  <p><strong>Entrada bruta</strong><span>{money(saleGross)}</span></p>
                  <p><strong>Custo total</strong><span>{money(saleCost)}</span></p>
                  <p><strong>Lucro</strong><span>{money(saleProfit)}</span></p>
                </div>
              </>
            ) : (
              <>
                <Select label="Tipo" value={form.type} onChange={(event) => {
                  const type = event.target.value as "entrada" | "saida";
                  setForm({ ...form, type, direction_type: type === "entrada" ? "patrocinio" : "compra_pecas" });
                }} required>
                  <option value="entrada">Entrada</option>
                  <option value="saida">Saída</option>
                </Select>
                <Input label="Valor" inputMode="decimal" value={form.amount} onChange={(event) => setForm({ ...form, amount: event.target.value })} required />
                <Input label="Data" type="date" value={form.date} onChange={(event) => setForm({ ...form, date: event.target.value })} required />
                <Input label="Categoria" value={form.category} onChange={(event) => setForm({ ...form, category: event.target.value })} required />
                <Select label="Forma de pagamento" value={form.payment_method} onChange={(event) => setForm({ ...form, payment_method: event.target.value })} required>
                  {paymentMethods.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                </Select>
                <Select label={form.type === "entrada" ? "Origem da entrada" : "Destino da saída"} value={form.direction_type} onChange={(event) => setForm({ ...form, direction_type: event.target.value })} required>
                  {(form.type === "entrada" ? incomeSources : expenseDestinations).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                </Select>
                <Input label={form.type === "entrada" ? "Nome da origem" : "Favorecido/fornecedor"} value={form.direction_name} onChange={(event) => setForm({ ...form, direction_name: event.target.value })} required />
                <Input label="Descrição" value={form.description} onChange={(event) => setForm({ ...form, description: event.target.value })} required />
                <Textarea label="Observações" value={form.notes} onChange={(event) => setForm({ ...form, notes: event.target.value })} />
              </>
            )}
            <div className="action-row">
              <Button type="submit">{editing ? "Salvar alterações" : form.mode === "sale" ? "Registrar venda" : "Criar movimentação"}</Button>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>Cancelar</Button>
            </div>
          </form>
        </Modal>
      ) : null}

      {details ? (
        <Modal title="Detalhes da movimentação" onClose={() => setDetails(null)} actions={canManageFinance ? <><Button variant="outline" onClick={() => openEdit(details)}>Editar</Button>{details.status === "active" ? <Button variant="danger" onClick={() => cancel(details)}>Cancelar movimentação</Button> : null}</> : undefined}>
          <div className="detail-grid">
            <p><strong>Tipo</strong><span>{details.type === "entrada" ? "Entrada" : "Saída"}</span></p>
            <p><strong>Valor</strong><span>{money(details.amount_cents)}</span></p>
            <p><strong>Data</strong><span>{formatDate(details.date)}</span></p>
            <p><strong>Categoria</strong><span>{details.category}</span></p>
            <p><strong>Forma de pagamento</strong><span>{labelFrom(paymentMethods, details.payment_method)}</span></p>
            <p><strong>{details.type === "entrada" ? "Origem" : "Destino"}</strong><span>{details.type === "entrada" ? labelFrom(incomeSources, details.source_type) : labelFrom(expenseDestinations, details.destination_type)}</span></p>
            <p><strong>Nome</strong><span>{details.type === "entrada" ? details.source_name : details.destination_name}</span></p>
            <p><strong>Responsável</strong><span>{details.created_by_name || "-"}</span></p>
            <p><strong>Status</strong><span>{statusLabel(details.status)}</span></p>
            <p><strong>Observações</strong><span>{details.notes || "-"}</span></p>
          </div>
        </Modal>
      ) : null}
    </Layout>
  );
}
