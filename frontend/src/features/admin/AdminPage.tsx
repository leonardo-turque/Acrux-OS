import { useEffect, useState } from "react";
import { Activity, ClipboardCheck, ShieldCheck, UserCheck, UserX } from "lucide-react";
import { Link } from "react-router-dom";
import { Alert, Badge, Button, Card, EmptyState, PageHeader, Skeleton, StatCard } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { adminDashboard, listRegistrations, Registration, systemStatus, SystemStatus } from "../../lib/api";
import { statusLabel } from "../../lib/status";

export function AdminPage() {
  const [stats, setStats] = useState<Awaited<ReturnType<typeof adminDashboard>> | null>(null);
  const [registrations, setRegistrations] = useState<Registration[]>([]);
  const [status, setStatus] = useState<SystemStatus | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([adminDashboard(), listRegistrations("pending_admin_approval"), systemStatus()])
      .then(([dashboardData, registrationData, systemData]) => {
        setStats(dashboardData);
        setRegistrations(registrationData.items ?? []);
        setStatus(systemData);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar administração"));
  }, []);

  const facialReady = Boolean(status?.facial.ready);

  return (
    <AdminLayout>
      <PageHeader eyebrow="Visão geral" title="Painel administrativo" subtitle="Controle operacional do Acrux OS: identidades, acessos, saúde dos serviços e pendências de aprovação." action={<Link to="/admin/registrations"><Button>Ver solicitações</Button></Link>} />
      {error ? <Alert tone="danger">{error}</Alert> : null}
      {stats ? (
        <>
          <div className="metric-grid admin-metric-grid">
            <StatCard label="Cadastros pendentes" value={stats.pending_registrations} detail="Aguardando análise" icon={<ClipboardCheck size={22} />} />
            <StatCard label="Usuários ativos" value={stats.approved_users} detail="Com acesso aprovado" icon={<UserCheck size={22} />} />
            <StatCard label="Cadastros rejeitados" value={stats.rejected_registrations} detail="Histórico de recusas" icon={<UserX size={22} />} />
            <StatCard label="Reconhecimento facial" value={<Badge tone={facialReady ? "success" : "warning"}>{facialReady ? "Pronto" : "Iniciando"}</Badge>} detail={status?.facial.health ?? stats.facial_status} icon={<ShieldCheck size={22} />} />
          </div>
          <section className="admin-dashboard-grid">
            <Card className="admin-panel admin-requests-panel">
              <header className="panel-header">
                <div>
                  <p className="eyebrow">Fila de análise</p>
                  <h2>Últimas solicitações</h2>
                </div>
                <Link to="/admin/registrations">Ver todas</Link>
              </header>
              {registrations.length === 0 ? <EmptyState title="Nenhuma solicitação pendente" text="Quando novos membros confirmarem email e facial, eles aparecerão nesta fila." /> : (
                <div className="request-list">
                  {registrations.slice(0, 5).map((item) => (
                    <Link to={`/admin/registrations/${item.id}`} key={item.id} className="request-item">
                      <div>
                        <strong>{item.full_name}</strong>
                        <span>{item.email}</span>
                      </div>
                      <Badge tone={item.face_enrolled && item.email_confirmed ? "success" : "warning"}>{statusLabel(item.status)}</Badge>
                    </Link>
                  ))}
                </div>
              )}
            </Card>
            <Card className="admin-panel">
              <header className="panel-header">
                <div>
                  <p className="eyebrow">Serviços</p>
                  <h2>Status operacional</h2>
                </div>
                <Activity size={22} aria-hidden="true" />
              </header>
              <div className="service-status-list">
                <div><span>Backend</span><Badge tone={status?.backend === "ok" ? "success" : "danger"}>{status?.backend ?? statusLabel(stats.backend_status)}</Badge></div>
                <div><span>Banco de dados</span><Badge tone={status?.database === "ok" ? "success" : "danger"}>{status?.database ?? "desconhecido"}</Badge></div>
                <div><span>Facial API</span><Badge tone={facialReady ? "success" : "warning"}>{facialReady ? "Pronta" : "Carregando"}</Badge></div>
              </div>
              {!facialReady ? <Alert tone="warning">O reconhecimento facial pode ficar indisponível enquanto os modelos carregam.</Alert> : null}
            </Card>
            <Card className="admin-panel">
              <header className="panel-header">
                <div>
                  <p className="eyebrow">Ações rápidas</p>
                  <h2>Rotina administrativa</h2>
                </div>
              </header>
              <div className="quick-action-grid">
                <Link to="/admin/users"><Button variant="outline">Gerenciar usuários</Button></Link>
                <Link to="/admin/settings"><Button variant="outline">Perfil e facial</Button></Link>
                <Link to="/admin/reports"><Button variant="outline">Ver relatórios</Button></Link>
                <Link to="/admin/access"><Button variant="outline">Acesso e bloqueios</Button></Link>
              </div>
            </Card>
          </section>
        </>
      ) : <Card><Skeleton lines={5} /></Card>}
    </AdminLayout>
  );
}
