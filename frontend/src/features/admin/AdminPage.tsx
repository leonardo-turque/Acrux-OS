import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Badge, Button, EmptyState, PageHeader, StatCard } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { adminDashboard } from "../../lib/api";
import { statusLabel } from "../../lib/status";

export function AdminPage() {
  const [stats, setStats] = useState<Awaited<ReturnType<typeof adminDashboard>> | null>(null);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => { adminDashboard().then(setStats).catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar administração")); }, []);
  return (
    <AdminLayout>
      <PageHeader eyebrow="Visão geral" title="Painel administrativo" subtitle="Aprovação de identidade, status operacional e governança do Sirius OS." action={<Link to="/admin/registrations"><Button>Ver solicitações</Button></Link>} />
      {error ? <p className="error-text">{error}</p> : null}
      {stats ? (
        <div className="metric-grid">
          <StatCard label="Cadastros pendentes" value={stats.pending_registrations} />
          <StatCard label="Usuários ativos" value={stats.approved_users} />
          <StatCard label="Cadastros rejeitados" value={stats.rejected_registrations} />
          <StatCard label="Facial" value={<Badge tone={stats.facial_active ? "success" : "danger"}>{stats.facial_active ? "Ativo" : "Inativo"}</Badge>} detail={statusLabel(stats.backend_status)} />
        </div>
      ) : <EmptyState title="Carregando" text="Consultando indicadores do sistema." />}
    </AdminLayout>
  );
}
