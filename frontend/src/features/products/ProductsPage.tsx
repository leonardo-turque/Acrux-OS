import { FormEvent, useEffect, useMemo, useState } from "react";
import { Alert, Badge, Button, Card, EmptyState, Input, Modal, PageHeader, Select, StatCard, Textarea } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Product, ProductPayload, activateProduct, createProduct, deactivateProduct, listProducts, updateProduct } from "../../lib/api";
import { useAuth, usePermissions } from "../../lib/auth";
import { statusLabel, statusTone } from "../../lib/status";

type ProductForm = {
  name: string;
  description: string;
  sale_price: string;
  cost_price: string;
  minimum_sale_quantity: string;
  status: "active" | "inactive";
};

const emptyProductForm = (): ProductForm => ({
  name: "",
  description: "",
  sale_price: "",
  cost_price: "0,00",
  minimum_sale_quantity: "1",
  status: "active",
});

function money(cents = 0) {
  return new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" }).format(cents / 100);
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

function payloadFromForm(form: ProductForm): ProductPayload | null {
  const sale = centsFromBRL(form.sale_price);
  const cost = centsFromBRL(form.cost_price);
  const minimum = Number.parseInt(form.minimum_sale_quantity, 10);
  if (!form.name.trim() || sale <= 0 || cost < 0 || !Number.isFinite(minimum) || minimum <= 0) {
    return null;
  }
  return {
    name: form.name.trim(),
    description: form.description.trim(),
    sale_price_cents: sale,
    cost_price_cents: cost,
    minimum_sale_quantity: minimum,
    status: form.status,
  };
}

export function ProductsPage() {
  const auth = useAuth();
  const permissions = usePermissions();
  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;
  const canManageProducts = permissions.canAccessAllAreas;
  const [items, setItems] = useState<Product[]>([]);
  const [filters, setFilters] = useState({ status: "", q: "" });
  const [form, setForm] = useState<ProductForm>(emptyProductForm);
  const [editing, setEditing] = useState<Product | null>(null);
  const [details, setDetails] = useState<Product | null>(null);
  const [formOpen, setFormOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);

  const params = useMemo(() => Object.fromEntries(Object.entries(filters).filter(([, value]) => value.trim() !== "")), [filters]);
  const activeItems = items.filter((item) => item.status === "active");
  const totalMinimumRevenue = activeItems.reduce((sum, item) => sum + item.minimum_sale_revenue_cents, 0);
  const totalMinimumProfit = activeItems.reduce((sum, item) => sum + item.minimum_sale_profit_cents, 0);

  async function load() {
    setLoading(true);
    try {
      const data = await listProducts(params);
      setItems(data.items ?? []);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao carregar produtos");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(); }, [params]);

  function openCreate() {
    if (!canManageProducts) {
      setError("Apenas Admin ou membros da área Gestão podem administrar produtos.");
      return;
    }
    setEditing(null);
    setForm(emptyProductForm());
    setFormOpen(true);
    setError(null);
  }

  function openEdit(item: Product) {
    if (!canManageProducts) {
      setError("Apenas Admin ou membros da área Gestão podem administrar produtos.");
      return;
    }
    setEditing(item);
    setForm({
      name: item.name,
      description: item.description,
      sale_price: brlFromCents(item.sale_price_cents),
      cost_price: brlFromCents(item.cost_price_cents),
      minimum_sale_quantity: String(item.minimum_sale_quantity),
      status: item.status,
    });
    setDetails(null);
    setFormOpen(true);
    setError(null);
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    const payload = payloadFromForm(form);
    if (!payload) {
      setError("Preencha nome, venda, custo e quantidade mínima com valores válidos.");
      return;
    }
    if (editing) {
      await updateProduct(editing.id, payload);
      setMessage("Produto atualizado.");
    } else {
      await createProduct(payload);
      setMessage("Produto criado.");
    }
    setFormOpen(false);
    setEditing(null);
    await load();
  }

  async function toggleStatus(item: Product) {
    if (!canManageProducts) return;
    if (item.status === "active") {
      await deactivateProduct(item.id);
      setMessage("Produto desativado.");
    } else {
      await activateProduct(item.id);
      setMessage("Produto ativado.");
    }
    setDetails(null);
    await load();
  }

  const preview = payloadFromForm(form);
  const previewProfit = preview ? preview.sale_price_cents - preview.cost_price_cents : 0;
  const previewMinimum = preview ? previewProfit * preview.minimum_sale_quantity : 0;

  return (
    <Layout>
      <PageHeader
        eyebrow="Produtos"
        title="Catálogo financeiro"
        subtitle="Produtos pré-programados para vendas, entradas financeiras e relatórios de lucro."
        action={canManageProducts ? <Button onClick={openCreate}>Novo produto</Button> : undefined}
      />
      {!canManageProducts ? <Alert tone="info">Você pode visualizar produtos. Apenas Admin ou membros da área Gestão podem cadastrar e editar.</Alert> : null}
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}

      <section className="metric-grid">
        <StatCard label="Produtos ativos" value={activeItems.length} />
        <StatCard label="Produtos listados" value={items.length} />
        <StatCard label="Receita mínima ativa" value={money(totalMinimumRevenue)} />
        <StatCard label="Lucro mínimo ativo" value={money(totalMinimumProfit)} />
      </section>

      <Card>
        <div className="finance-filter-grid">
          <Input label="Buscar produto" value={filters.q} onChange={(event) => setFilters({ ...filters, q: event.target.value })} />
          <Select label="Status" value={filters.status} onChange={(event) => setFilters({ ...filters, status: event.target.value })}>
            <option value="">Todos</option>
            <option value="active">Ativos</option>
            <option value="inactive">Inativos</option>
          </Select>
          <Button variant="outline" onClick={() => setFilters({ status: "", q: "" })}>Limpar filtros</Button>
        </div>
      </Card>

      <Card>
        <h3>Produtos cadastrados</h3>
        <div className="table-list">
          {loading ? <p className="text-muted">Carregando produtos...</p> : null}
          {!loading && items.length === 0 ? <EmptyState title="Nenhum produto" text="Produtos cadastrados aparecerão aqui." action={canManageProducts ? <Button onClick={openCreate}>Novo produto</Button> : undefined} /> : items.map((item) => (
            <button type="button" className="table-row clickable-row finance-row" key={item.id} onClick={() => setDetails(item)}>
              <span><strong>{item.name}</strong><small>{item.description || "Sem descrição"}</small></span>
              <span>{money(item.sale_price_cents)}</span>
              <span>{money(item.cost_price_cents)}</span>
              <span>{item.minimum_sale_quantity} un.</span>
              <strong className={item.unit_profit_cents >= 0 ? "success-text" : "error-text"}>{money(item.unit_profit_cents)}</strong>
              <Badge tone={statusTone(item.status)}>{statusLabel(item.status)}</Badge>
            </button>
          ))}
        </div>
      </Card>

      {formOpen ? (
        <Modal title={editing ? "Editar produto" : "Novo produto"} onClose={() => setFormOpen(false)} size="lg">
          <form className="form-stack two-col" onSubmit={submit}>
            <Input label="Nome" value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} required />
            <Select label="Status" value={form.status} onChange={(event) => setForm({ ...form, status: event.target.value as ProductForm["status"] })}>
              <option value="active">Ativo</option>
              <option value="inactive">Inativo</option>
            </Select>
            <Input label="Valor de venda por unidade" inputMode="decimal" value={form.sale_price} onChange={(event) => setForm({ ...form, sale_price: event.target.value })} required />
            <Input label="Valor de compra por unidade" inputMode="decimal" value={form.cost_price} onChange={(event) => setForm({ ...form, cost_price: event.target.value })} required />
            <Input label="Quantidade mínima de venda" type="number" min="1" value={form.minimum_sale_quantity} onChange={(event) => setForm({ ...form, minimum_sale_quantity: event.target.value })} required />
            <Textarea label="Descrição" value={form.description} onChange={(event) => setForm({ ...form, description: event.target.value })} />
            <div className="detail-grid">
              <p><strong>Lucro por unidade</strong><span>{money(previewProfit)}</span></p>
              <p><strong>Lucro da venda mínima</strong><span>{money(previewMinimum)}</span></p>
            </div>
            <div className="action-row">
              <Button type="submit">{editing ? "Salvar alterações" : "Criar produto"}</Button>
              <Button type="button" variant="outline" onClick={() => setFormOpen(false)}>Cancelar</Button>
            </div>
          </form>
        </Modal>
      ) : null}

      {details ? (
        <Modal title="Detalhes do produto" onClose={() => setDetails(null)} actions={canManageProducts ? <><Button variant="outline" onClick={() => openEdit(details)}>Editar</Button><Button variant={details.status === "active" ? "danger" : "primary"} onClick={() => toggleStatus(details)}>{details.status === "active" ? "Desativar" : "Ativar"}</Button></> : undefined}>
          <div className="detail-grid">
            <p><strong>Nome</strong><span>{details.name}</span></p>
            <p><strong>Status</strong><span>{statusLabel(details.status)}</span></p>
            <p><strong>Venda por unidade</strong><span>{money(details.sale_price_cents)}</span></p>
            <p><strong>Compra por unidade</strong><span>{money(details.cost_price_cents)}</span></p>
            <p><strong>Quantidade mínima</strong><span>{details.minimum_sale_quantity}</span></p>
            <p><strong>Lucro por unidade</strong><span>{money(details.unit_profit_cents)}</span></p>
            <p><strong>Receita mínima</strong><span>{money(details.minimum_sale_revenue_cents)}</span></p>
            <p><strong>Custo mínimo</strong><span>{money(details.minimum_sale_cost_cents)}</span></p>
            <p><strong>Lucro mínimo</strong><span>{money(details.minimum_sale_profit_cents)}</span></p>
            <p><strong>Descrição</strong><span>{details.description || "-"}</span></p>
          </div>
        </Modal>
      ) : null}
    </Layout>
  );
}
