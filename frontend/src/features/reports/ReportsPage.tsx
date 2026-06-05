import { useEffect, useMemo, useState } from "react";
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { Alert, Button, ChartCard, EmptyState, PageHeader, StatCard } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { reportExportURL, reportsDashboard } from "../../lib/api";
import { useAuth } from "../../lib/auth";

type Row = Record<string, string | number>;

function rows(value: unknown): Row[] {
  return Array.isArray(value) ? value.filter((item): item is Row => typeof item === "object" && item !== null) : [];
}

export function ReportsPage() {
  const auth = useAuth();
  const [data, setData] = useState<Record<string, unknown>>({});
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    reportsDashboard().then(setData).catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar relatórios"));
  }, []);

  const hours = useMemo(() => rows(data.hours), [data]);
  const areaHours = useMemo(() => rows(data.area_hours), [data]);
  const totalHours = hours.reduce((sum, item) => sum + Number(item.hours ?? 0), 0);
  const sessions = hours.reduce((sum, item) => sum + Number(item.sessions ?? 0), 0);
  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;

  return (
    <Layout>
      <PageHeader
        eyebrow="Relatórios"
        title="Indicadores de presença"
        subtitle="Horas, sessões e distribuição por área respeitando as permissões do usuário atual."
        action={<a href={reportExportURL()}><Button variant="outline">Exportar CSV</Button></a>}
      />
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <section className="metric-grid">
        <StatCard label="Membros no relatório" value={hours.length} />
        <StatCard label="Áreas" value={areaHours.length} />
        <StatCard label="Sessões" value={sessions} />
        <StatCard label="Horas registradas" value={`${totalHours.toFixed(1)}h`} />
      </section>
      <ChartCard title="Horas por membro">
        {hours.length === 0 ? <EmptyState title="Sem dados de presença" text="Os gráficos serão preenchidos após os primeiros registros de ponto." /> : (
          <div style={{ width: "100%", height: 320 }}>
            <ResponsiveContainer>
              <BarChart data={hours}>
                <CartesianGrid strokeDasharray="3 3" stroke="#d9e2ec" />
                <XAxis dataKey="member" tick={{ fontSize: 12 }} />
                <YAxis />
                <Tooltip formatter={(value) => [`${Number(value).toFixed(1)}h`, "Horas"]} />
                <Bar dataKey="hours" fill="#1d4ed8" radius={[6, 6, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        )}
      </ChartCard>
      <ChartCard title="Horas por área">
        <div className="chart-list">
          {areaHours.length === 0 ? <EmptyState title="Sem áreas no período" text="Nenhuma área tem horas registradas com os filtros atuais." /> : areaHours.map((item) => (
            <div className="chart-row" key={String(item.area)}>
              <span>{item.area}</span>
              <strong>{Number(item.hours ?? 0).toFixed(1)}h</strong>
            </div>
          ))}
        </div>
      </ChartCard>
    </Layout>
  );
}
