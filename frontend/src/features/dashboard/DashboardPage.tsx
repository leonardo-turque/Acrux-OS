import { useEffect, useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis, type TooltipContentProps, type TooltipValueType } from "recharts";
import { Alert, Badge, Button, Card, EmptyState, Modal, Skeleton, StatCard } from "../../components/ui";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { attendanceActivity, attendanceMe, dashboardMe, listCalendarEvents, systemStatus, AttendanceActivity, CalendarEvent, SystemStatus, User, WorkSession } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { userAreaNames } from "../../lib/permissions";
import { roleLabel, statusLabel, statusTone } from "../../lib/status";

const get = (item: unknown, ...keys: string[]) => keys.map((key) => (item as Record<string, unknown>)?.[key]).find((value) => value !== undefined && value !== null) as string | undefined;

type ActivityChartPoint = {
  date: string;
  totalHours: number;
  entriesCount: number;
};

function formatHours(value: number) {
  if (!Number.isFinite(value) || value <= 0) return "0h";
  if (value < 0.05) return "<0,1h";
  return `${value.toLocaleString("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 })}h`;
}

function formatTime(value?: string) {
  if (!value) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "-" : date.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
}

function formatDateTime(value?: string) {
  if (!value) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "-" : date.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit" });
}

function formatDateLabel(value: string) {
  const [year, month, day] = value.split("-");
  return `${day}/${month}/${year}`;
}

function localISODate(date: Date) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function addDays(date: Date, days: number) {
  const next = new Date(date);
  next.setDate(next.getDate() + days);
  return next;
}

function eventOccursToday(event: CalendarEvent) {
  const startsAt = get(event, "StartsAt", "starts_at");
  if (!startsAt) return false;
  const start = new Date(startsAt);
  if (Number.isNaN(start.getTime())) return false;
  const endValue = get(event, "EndsAt", "ends_at");
  const end = endValue ? new Date(endValue) : start;
  const todayStart = new Date();
  todayStart.setHours(0, 0, 0, 0);
  const tomorrowStart = addDays(todayStart, 1);
  return start < tomorrowStart && (Number.isNaN(end.getTime()) ? start : end) >= todayStart;
}

function normalizeActivity(activity: AttendanceActivity | null): AttendanceActivity | null {
  if (!activity) return null;
  const total = Number(activity.total_hours ?? 0);
  if (!Number.isFinite(total) || total <= 0) {
    return { ...activity, total_hours: 0, active_days: 0, current_streak_days: 0, average_active_hours: 0, weekly_average_hours: 0, items: activity.items.map((item) => ({ ...item, total_hours: 0, entries_count: 0 })) };
  }
  return activity;
}

function buildChartData(activity: AttendanceActivity | null): ActivityChartPoint[] {
  const items = activity?.items ?? [];
  if (items.length > 0) {
    return items.map((item) => ({
      date: item.date,
      totalHours: Number.isFinite(item.total_hours) ? item.total_hours : 0,
      entriesCount: item.entries_count ?? 0,
    }));
  }

  const end = new Date();
  const start = addDays(end, -89);
  return Array.from({ length: 90 }, (_, index) => {
    const date = addDays(start, index);
    return { date: localISODate(date), totalHours: 0, entriesCount: 0 };
  });
}

function formatAxisDate(value: string) {
  const date = new Date(`${value}T12:00:00`);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString("pt-BR", { day: "2-digit", month: "short" }).replace(".", "");
}

function formatAxisHours(value: string | number) {
  const hours = Number(value);
  if (!Number.isFinite(hours)) return "";
  return `${hours.toLocaleString("pt-BR", { maximumFractionDigits: 1 })}h`;
}

function ActivityTooltip({ active, payload }: TooltipContentProps<TooltipValueType, string | number>) {
  if (!active || !payload?.length) return null;
  const point = payload[0]?.payload as ActivityChartPoint | undefined;
  if (!point) return null;
  return (
    <div className="activity-tooltip">
      <strong>{formatDateLabel(point.date)}</strong>
      <span>{formatHours(point.totalHours)} trabalhadas</span>
      <span>{point.entriesCount} jornada{point.entriesCount === 1 ? "" : "s"}</span>
    </div>
  );
}

function ActivityLineChart({ activity }: { activity: AttendanceActivity | null }) {
  const normalized = normalizeActivity(activity);
  const chartData = buildChartData(normalized);
  const hasActivity = (normalized?.total_hours ?? 0) > 0;

  return (
    <Card className="activity-card">
      <header className="activity-header">
        <div>
          <p className="eyebrow">Atividade</p>
          <h2>Atividade dos últimos 3 meses</h2>
          <p>Horas finalizadas por dia.</p>
        </div>
        <div className="activity-metrics">
          <div><strong>{formatHours(normalized?.total_hours ?? 0)}</strong><span>Total</span></div>
          <div><strong>{normalized?.active_days ?? 0}</strong><span>Dias ativos</span></div>
          <div><strong>{normalized?.current_streak_days ?? 0}</strong><span>Sequência</span></div>
          <div><strong>{formatHours(normalized?.average_active_hours ?? 0)}</strong><span>Média ativa</span></div>
        </div>
      </header>
      {!hasActivity ? <EmptyState title="Nenhuma jornada finalizada neste período." text="Finalize uma jornada para ver a evolução diária de horas." /> : (
        <div className="activity-chart" aria-label="Horas finalizadas por dia nos últimos 3 meses">
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={chartData} margin={{ top: 10, right: 16, bottom: 4, left: 0 }}>
              <CartesianGrid stroke="#e6edf5" strokeDasharray="3 3" vertical={false} />
              <XAxis
                dataKey="date"
                tickFormatter={formatAxisDate}
                interval={13}
                minTickGap={18}
                axisLine={false}
                tickLine={false}
                tickMargin={10}
                tick={{ fill: "#667085", fontSize: 12 }}
              />
              <YAxis
                width={42}
                tickFormatter={formatAxisHours}
                axisLine={false}
                tickLine={false}
                tickMargin={8}
                tick={{ fill: "#667085", fontSize: 12 }}
              />
              <Tooltip content={ActivityTooltip} cursor={{ stroke: "#98a2b3", strokeWidth: 1 }} />
              <Line
                type="monotone"
                dataKey="totalHours"
                stroke="#1d4ed8"
                strokeWidth={2.5}
                dot={false}
                activeDot={{ r: 5, stroke: "#ffffff", strokeWidth: 2, fill: "#1d4ed8" }}
                isAnimationActive={false}
              />
            </LineChart>
          </ResponsiveContainer>
        </div>
      )}
    </Card>
  );
}

export function DashboardPage() {
  const [params] = useSearchParams();
  const [me, setMe] = useState<User | null>(null);
  const [attendance, setAttendance] = useState<WorkSession[]>([]);
  const [activity, setActivity] = useState<AttendanceActivity | null>(null);
  const [events, setEvents] = useState<CalendarEvent[]>([]);
  const [serviceStatus, setServiceStatus] = useState<SystemStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [todayModalClosed, setTodayModalClosed] = useState(false);

  useEffect(() => {
    Promise.all([dashboardMe(), attendanceMe(), listCalendarEvents(), attendanceActivity(), systemStatus()])
      .then(([user, attendanceData, eventData, activityData, statusData]) => {
        setMe(user);
        setAttendance(attendanceData.items ?? []);
        setEvents(eventData.items ?? []);
        setActivity(activityData);
        setServiceStatus(statusData);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar painel"));
  }, []);

  const areas = useMemo(() => userAreaNames(me).map(areaLabel), [me]);
  const current = attendance.find((item) => get(item, "Status", "status") === "open");
  const normalizedActivity = normalizeActivity(activity);
  const recentHours = normalizedActivity?.total_hours ?? attendance.reduce((sum, item) => {
    const status = get(item, "Status", "status");
    if (status !== "completed" && status !== "adjusted") return sum;
    return sum + Number((item as WorkSession).duration_hours ?? 0);
  }, 0);
  const todayEvents = events.filter(eventOccursToday);
  const showTodayEventsModal = Boolean(me && todayEvents.length > 0 && !todayModalClosed);

  return (
    <DashboardLayout>
      <div className="dashboard-page">
        <header className="dashboard-hero">
          <div>
            <p className="eyebrow">Painel do membro</p>
            <h1>{me ? `Olá, ${me.full_name.split(" ")[0]}` : "Carregando painel"}</h1>
            <p>Resumo de presença, áreas e atividade recente.</p>
          </div>
          {me ? <Badge tone={statusTone(me.status)}>{statusLabel(me.status)} • {roleLabel(me.role)}</Badge> : null}
        </header>
        {params.get("forbidden") === "1" ? <Alert tone="danger">Você não tem permissão para acessar esta área.</Alert> : null}
        {error ? <Alert tone="danger">{error}</Alert> : null}
        {!me ? <Card><Skeleton lines={4} /></Card> : (
          <>
            {!me.face_enrolled ? <Alert tone="warning">Seu reconhecimento facial ainda não está cadastrado. Configure a facial para usar ponto, ações sensíveis e login facial sem interrupções.</Alert> : null}
            <section className="metric-grid dashboard-metrics">
              <StatCard label="Status da conta" value={statusLabel(me.status)} detail={roleLabel(me.role)} />
              <StatCard label="Áreas" value={areas.length || 0} detail={areas.join(", ") || "Sem área atribuída"} />
              <StatCard label="Ponto atual" value={current ? "Em andamento" : "Livre"} detail={current ? "Jornada aberta agora" : "Nenhuma jornada aberta"} />
              <StatCard label="Facial" value={me.face_enrolled ? "Cadastrada" : "Pendente"} detail={serviceStatus?.facial.ready ? "Serviço pronto" : "Serviço carregando"} />
              <StatCard label="Horas recentes" value={formatHours(recentHours)} detail="Últimos 90 dias finalizados" />
            </section>
            <section className="dashboard-main-grid">
              <ActivityLineChart activity={normalizedActivity} />
              <aside className="dashboard-side-stack">
                <Card className="compact-card guidance-card">
                  <h3>Próximos passos</h3>
                  <div className="mini-list">
                    <div><strong>{me.face_enrolled ? "Facial pronta" : "Cadastrar facial"}</strong><span>{me.face_enrolled ? "Seu rosto já protege ações sensíveis." : "Acesse configurações para iniciar o cadastro."}</span></div>
                    <div><strong>{current ? "Jornada aberta" : "Ponto disponível"}</strong><span>{current ? "Finalize a jornada ao concluir a atividade." : "Inicie uma jornada quando começar uma atividade."}</span></div>
                    <div><strong>{todayEvents.length ? "Evento hoje" : "Sem evento hoje"}</strong><span>{todayEvents.length ? "Confira a agenda antes de iniciar o ponto." : "Acompanhe novos eventos no calendário."}</span></div>
                  </div>
                </Card>
                <Card className="compact-card">
                  <h3>Agenda de hoje</h3>
                  {todayEvents.length === 0 ? <p className="text-muted">Nenhum evento agendado para hoje.</p> : (
                    <div className="mini-list">
                      {todayEvents.slice(0, 4).map((event) => (
                        <div key={get(event, "ID", "id")}>
                          <strong>{get(event, "Title", "title")}</strong>
                          <span>{get(event, "AreaName", "area_name")} • {formatTime(get(event, "StartsAt", "starts_at"))}</span>
                        </div>
                      ))}
                    </div>
                  )}
                </Card>
                <Card className="compact-card">
                  <h3>Conta</h3>
                  <div className="compact-detail-list">
                    <p><strong>Email</strong><span>{me.email}</span></p>
                    <p><strong>CPF</strong><span>{me.cpf_masked}</span></p>
                    <p><strong>Telefone</strong><span>{me.phone}</span></p>
                  </div>
                </Card>
                <div className="action-row side-actions">
                  <Link to="/attendance"><Button>{current ? "Finalizar jornada" : "Iniciar jornada"}</Button></Link>
                  <Link to="/calendar"><Button variant="outline">Ver calendário</Button></Link>
                </div>
              </aside>
            </section>
          </>
        )}
        {showTodayEventsModal ? (
          <Modal title="Eventos de hoje" description="Tarefas e compromissos agendados para hoje." onClose={() => setTodayModalClosed(true)}>
            <div className="today-events-modal">
              {todayEvents.map((event) => (
                <Card key={get(event, "ID", "id") ?? get(event, "Title", "title")} className="compact-card">
                  <p className="eyebrow">{get(event, "TargetType", "target_type") === "member" ? "Evento individual" : "Evento da área"}</p>
                  <h3>{get(event, "Title", "title")}</h3>
                  <p className="text-muted">
                    {get(event, "AreaName", "area_name")} • {formatDateTime(get(event, "StartsAt", "starts_at"))} até {formatDateTime(get(event, "EndsAt", "ends_at"))}
                  </p>
                  <p>{get(event, "Description", "description") || "Sem descrição."}</p>
                  {get(event, "Location", "location") ? <p><strong>Local</strong><span>{get(event, "Location", "location")}</span></p> : null}
                  {get(event, "MeetingURL", "meeting_url") ? <a href={get(event, "MeetingURL", "meeting_url")} target="_blank" rel="noreferrer">Abrir link</a> : null}
                </Card>
              ))}
              <div className="action-row">
                <Button onClick={() => setTodayModalClosed(true)}>Entendi</Button>
                <Link to="/calendar"><Button variant="outline">Ver calendário</Button></Link>
              </div>
            </div>
          </Modal>
        ) : null}
      </div>
    </DashboardLayout>
  );
}
