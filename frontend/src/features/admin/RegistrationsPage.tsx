import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Badge, Card, EmptyState, PageHeader } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { listRegistrations, Registration } from "../../lib/api";
import { statusLabel, statusTone } from "../../lib/status";

const filters = [
  { value: "", label: "Todos" },
  { value: "pending_admin_approval", label: "Aguardando aprovação" },
  { value: "pending_email_verification", label: "Aguardando email" },
  { value: "rejected", label: "Rejeitados" },
  { value: "approved", label: "Aprovados" },
];

export function RegistrationsPage() {
  const [items, setItems] = useState<Registration[]>([]);
  const [status, setStatus] = useState("");
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    setLoading(true);
    listRegistrations(status).then((r) => setItems(r.items)).finally(() => setLoading(false));
  }, [status]);
  return (
    <AdminLayout>
      <PageHeader eyebrow="Cadastro" title="Solicitações de cadastro" subtitle="Aprove ou rejeite solicitações após email confirmado e facial cadastrado." />
      <Card>
        <div className="filters">
          {filters.map((item) => <button key={item.value} onClick={() => setStatus(item.value)}>{item.label}</button>)}
        </div>
        {loading ? <p>Carregando...</p> : items.length === 0 ? <EmptyState title="Nenhuma solicitação" text="Não há cadastros para o filtro atual." /> : (
          <div className="table-list">
            {items.map((item) => (
              <Link to={`/admin/registrations/${item.id}`} className="table-row" key={item.id}>
                <strong>{item.full_name}</strong>
                <span>{item.cpf_masked}</span>
                <span>{item.email}</span>
                <span>{item.phone}</span>
                <Badge tone={statusTone(item.status)}>{statusLabel(item.status)}</Badge>
              </Link>
            ))}
          </div>
        )}
      </Card>
    </AdminLayout>
  );
}
