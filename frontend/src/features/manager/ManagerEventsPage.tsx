import { FormEvent, useEffect, useMemo, useState } from "react";
import { Alert, Badge, Button, Card, EmptyState, Input, PageHeader, Select } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Area, CalendarEvent, EventAttendanceReport, User, cancelManagerEvent, createManagerEvent, deleteManagerEvent, getManagerEventAttendance, listAreaMembers, listManagedAreas, listManagerEvents, managerEventAttendanceCSVURL, updateManagerEvent, updateManagerEventParticipant } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { useAuth, usePermissions } from "../../lib/auth";
import { statusLabel, statusTone } from "../../lib/status";

const get = (item: unknown, ...keys: string[]) => keys.map((key) => (item as Record<string, unknown>)?.[key]).find((value) => value !== undefined && value !== null) as string | undefined;
const areaId = (area: Area) => get(area, "ID", "id") ?? "";
const userId = (user: User) => user.id;

function formatDateTime(value?: string | null) {
  if (!value) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "-" : date.toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" });
}

function eventId(event: CalendarEvent) {
  return get(event, "ID", "id") ?? "";
}

function eventTitle(event: CalendarEvent) {
  return get(event, "Title", "title") ?? "Evento";
}

function eventArea(event: CalendarEvent) {
  return areaLabel(get(event, "AreaSlug", "area_slug") ?? get(event, "AreaName", "area_name"));
}

function participantStatusLabel(status: string) {
  switch (status) {
    case "attended": return "Presente";
    case "missed": return "Ausente";
    case "excused": return "Justificado";
    case "cancelled": return "Cancelado";
    default: return "Convidado";
  }
}

function toDateTimeLocal(value?: string | null) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const offset = date.getTimezoneOffset() * 60000;
  return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}

function minutesLabel(value?: number) {
  const minutes = Math.max(0, Math.round(value ?? 0));
  if (minutes < 60) return `${minutes} min`;
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  return rest ? `${hours}h ${rest}min` : `${hours}h`;
}

export function ManagerEventsPage() {
  const auth = useAuth();
  const permissions = usePermissions();
  const canTargetMembers = permissions.canAccessAllAreas;
  const [areas, setAreas] = useState<Area[]>([]);
  const [members, setMembers] = useState<User[]>([]);
  const [events, setEvents] = useState<CalendarEvent[]>([]);
  const [report, setReport] = useState<EventAttendanceReport | null>(null);
  const [filter, setFilter] = useState("all");
  const [area, setArea] = useState("");
  const [targetType, setTargetType] = useState<"area" | "member">("area");
  const [member, setMember] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [startsAt, setStartsAt] = useState("");
  const [endsAt, setEndsAt] = useState("");
  const [location, setLocation] = useState("");
  const [meetingUrl, setMeetingUrl] = useState("");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function loadEvents() {
    const data = await listManagerEvents();
    setEvents(data.items ?? []);
  }

  async function loadMembers(nextArea = area) {
    if (!canTargetMembers || !nextArea) {
      setMembers([]);
      setMember("");
      return;
    }
    const data = await listAreaMembers(nextArea);
    setMembers(data.items ?? []);
    if (data.items[0] && !data.items.some((item) => userId(item) === member)) {
      setMember(userId(data.items[0]));
    }
  }

  useEffect(() => {
    Promise.all([listManagedAreas(), listManagerEvents()])
      .then(([areaData, eventData]) => {
        setAreas(areaData.items ?? []);
        setEvents(eventData.items ?? []);
        const first = areaData.items?.[0];
        if (first) setArea(areaId(first));
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar eventos"));
  }, []);

  useEffect(() => { loadMembers().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar membros")); }, [area, canTargetMembers]);

  const filteredParticipants = useMemo(() => {
    const participants = report?.participants ?? [];
    if (filter === "all") return participants;
    return participants.filter((participant) => participant.status === filter);
  }, [filter, report]);
  const reportEventId = report ? eventId(report.event) : "";

  useEffect(() => {
    if (!reportEventId) return undefined;
    const timer = window.setInterval(() => {
      getManagerEventAttendance(reportEventId).then(setReport).catch(() => undefined);
    }, 30000);
    return () => window.clearInterval(timer);
  }, [reportEventId]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setMessage(null);
    if (!title.trim() || !area || !startsAt || !endsAt) {
      setError("Informe título, área, início e fim.");
      return;
    }
    const effectiveTargetType = canTargetMembers ? targetType : "area";
    if (effectiveTargetType === "member" && !member) {
      setError("Selecione o membro do evento individual.");
      return;
    }
    const start = new Date(startsAt);
    const end = new Date(endsAt);
    if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()) || end <= start) {
      setError("O fim deve ser depois do início.");
      return;
    }
    const payload = {
      title,
      description,
      areaId: area,
      targetType: effectiveTargetType,
      targetUserId: effectiveTargetType === "member" ? member : undefined,
      startsAt: start.toISOString(),
      endsAt: end.toISOString(),
      location,
      meetingUrl: meetingUrl || null,
    };
    if (editingId) {
      await updateManagerEvent(editingId, payload);
    } else {
      await createManagerEvent(payload);
    }
    setTitle("");
    setDescription("");
    setStartsAt("");
    setEndsAt("");
    setLocation("");
    setMeetingUrl("");
    setTargetType("area");
    setEditingId(null);
    setMessage(editingId ? "Evento atualizado." : "Evento criado.");
    await loadEvents();
  }

  function startEdit(item: CalendarEvent) {
    const id = eventId(item);
    setEditingId(id);
    setTitle(eventTitle(item));
    setDescription(get(item, "Description", "description") ?? "");
    setArea(get(item, "AreaID", "area_id") ?? "");
    setTargetType(canTargetMembers && get(item, "TargetType", "target_type") === "member" ? "member" : "area");
    setMember(get(item, "TargetUserID", "target_user_id") ?? "");
    setStartsAt(toDateTimeLocal(get(item, "StartsAt", "starts_at")));
    setEndsAt(toDateTimeLocal(get(item, "EndsAt", "ends_at")));
    setLocation(get(item, "Location", "location") ?? "");
    setMeetingUrl(get(item, "MeetingURL", "meeting_url") ?? "");
  }

  function clearForm() {
    setEditingId(null);
    setTitle("");
    setDescription("");
    setStartsAt("");
    setEndsAt("");
    setLocation("");
    setMeetingUrl("");
    setTargetType("area");
  }

  async function openReport(id: string) {
    setError(null);
    const data = await getManagerEventAttendance(id);
    setReport(data);
    setFilter("all");
  }

  async function updateParticipant(userID: string, status: string) {
    if (!report) return;
    const updated = await updateManagerEventParticipant(eventId(report.event), userID, { status });
    setReport(updated);
  }

  async function cancelEvent(id: string) {
    await cancelManagerEvent(id);
    setMessage("Evento cancelado.");
    await loadEvents();
    if (report && eventId(report.event) === id) await openReport(id);
  }

  async function removeEvent(id: string) {
    await deleteManagerEvent(id);
    setMessage("Evento excluído.");
    if (report && eventId(report.event) === id) setReport(null);
    await loadEvents();
  }

  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;

  return (
    <Layout>
      <PageHeader
        eyebrow="Eventos da gestão"
        title="Eventos"
        subtitle={canTargetMembers ? "Crie eventos por área ou por membro e acompanhe comparecimento." : "Crie eventos por área e acompanhe comparecimento."}
      />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      {areas.length === 0 ? <EmptyState title="Nenhuma área gerenciada" text="Você não possui áreas disponíveis para gestão de eventos." /> : (
        <>
          <Card>
            <h3>{editingId ? "Editar evento" : "Criar evento"}</h3>
            <form className="form-stack two-col" onSubmit={submit}>
              <Select label="Área" value={area} onChange={(e) => setArea(e.target.value)} required>
                {areas.map((item) => <option key={areaId(item)} value={areaId(item)}>{areaLabel(get(item, "Slug", "slug") ?? get(item, "Name", "name"))}</option>)}
              </Select>
              {canTargetMembers ? (
                <Select label="Destino" value={targetType} onChange={(e) => setTargetType(e.target.value as "area" | "member")}>
                  <option value="area">Time inteiro</option>
                  <option value="member">Membro específico</option>
                </Select>
              ) : null}
              {canTargetMembers && targetType === "member" ? (
                <Select label="Membro" value={member} onChange={(e) => setMember(e.target.value)} required>
                  {members.map((item) => <option key={userId(item)} value={userId(item)}>{item.full_name}</option>)}
                </Select>
              ) : null}
              <Input label="Título" value={title} onChange={(e) => setTitle(e.target.value)} required />
              <Input label="Início" type="datetime-local" value={startsAt} onChange={(e) => setStartsAt(e.target.value)} required />
              <Input label="Fim" type="datetime-local" value={endsAt} onChange={(e) => setEndsAt(e.target.value)} required />
              <Input label="Local" value={location} onChange={(e) => setLocation(e.target.value)} />
              <Input label="Link" value={meetingUrl} onChange={(e) => setMeetingUrl(e.target.value)} />
              <Input label="Descrição" value={description} onChange={(e) => setDescription(e.target.value)} />
              <div className="action-row">
                <Button>{editingId ? "Salvar alterações" : "Criar evento"}</Button>
                {editingId ? <Button type="button" variant="outline" onClick={clearForm}>Cancelar edição</Button> : null}
              </div>
            </form>
          </Card>

          <section className="manager-events-grid">
            <div className="table-list">
              {events.length === 0 ? <EmptyState title="Sem eventos" text="Eventos criados nas suas áreas aparecerão aqui." /> : events.map((item) => {
                const id = eventId(item);
                const status = get(item, "Status", "status") ?? "active";
                const target = canTargetMembers && get(item, "TargetType", "target_type") === "member" ? "Membro específico" : "Time inteiro";
                return (
                  <Card key={id} className="manager-event-card">
                    <div>
                      <p className="eyebrow">{eventArea(item)}</p>
                      <h3>{eventTitle(item)}</h3>
                      <p className="text-muted">{formatDateTime(get(item, "StartsAt", "starts_at"))} até {formatDateTime(get(item, "EndsAt", "ends_at"))}</p>
                      <p>{get(item, "Description", "description") || "Sem descrição."}</p>
                      <p><strong>Destino</strong><span>{target}</span></p>
                    </div>
                    <div className="event-actions">
                      <Badge tone={statusTone(status)}>{statusLabel(status)}</Badge>
                      <Button variant="outline" onClick={() => openReport(id)}>Abrir detalhe</Button>
                      <Button variant="outline" onClick={() => startEdit(item)}>Editar</Button>
                      {status !== "cancelled" ? <Button variant="danger" onClick={() => cancelEvent(id)}>Cancelar</Button> : null}
                      <Button variant="danger" onClick={() => removeEvent(id)}>Excluir</Button>
                    </div>
                  </Card>
                );
              })}
            </div>

            <Card className="event-report-panel">
              {!report ? <EmptyState title="Selecione um evento" text="Abra um relatório para ver presença, ausência e justificativas." /> : (
                <>
                  <p className="eyebrow">Comparecimento</p>
                  <h3>{eventTitle(report.event)}</h3>
                  <a className="ui-button ui-button-outline ui-button-sm" href={managerEventAttendanceCSVURL(eventId(report.event))}>Exportar CSV</a>
                  <div className="event-report-stats">
                    <div><strong>{report.total_invited}</strong><span>Convidados</span></div>
                    <div><strong>{report.total_attended}</strong><span>Presentes</span></div>
                    <div><strong>{report.live_present ?? 0}</strong><span>Ao vivo</span></div>
                    <div><strong>{report.total_missed}</strong><span>Ausentes</span></div>
                    <div><strong>{report.attendance_percent.toFixed(0)}%</strong><span>Comparecimento</span></div>
                    <div><strong>{minutesLabel(report.average_presence_minutes)}</strong><span>Média no evento</span></div>
                  </div>
                  <div className="event-report-bars">
                    <div><span>Comparecimento</span><strong style={{ width: `${Math.min(100, report.attendance_percent)}%` }} /></div>
                    <div><span>Presença ao vivo</span><strong style={{ width: `${report.total_invited ? Math.min(100, ((report.live_present ?? 0) / report.total_invited) * 100) : 0}%` }} /></div>
                  </div>
                  <p className="text-muted">{report.criteria}</p>
                  <div className="filters">
                    <button type="button" onClick={() => setFilter("all")}>Todos</button>
                    <button type="button" onClick={() => setFilter("attended")}>Presentes</button>
                    <button type="button" onClick={() => setFilter("missed")}>Ausentes</button>
                    <button type="button" onClick={() => setFilter("excused")}>Justificados</button>
                  </div>
                  <div className="participant-list">
                    {filteredParticipants.map((participant) => (
                      <div key={participant.user_id} className="participant-row">
                        <div>
                          <strong>{participant.full_name}</strong>
                          <span>{participant.email}</span>
                          <span>{participant.checked_in_at ? `Presença: ${formatDateTime(participant.checked_in_at)}` : "Presença não confirmada por ponto"}</span>
                          <span>Tempo no evento: {minutesLabel(participant.presence_minutes)}</span>
                        </div>
                        <div className="participant-actions">
                          {participant.live ? <Badge tone="info">Ao vivo</Badge> : null}
                          <Badge tone={participant.status === "attended" ? "success" : participant.status === "missed" ? "danger" : "warning"}>{participantStatusLabel(participant.status)}</Badge>
                          <Button size="sm" variant="outline" onClick={() => updateParticipant(participant.user_id, "attended")}>Presente</Button>
                          <Button size="sm" variant="outline" onClick={() => updateParticipant(participant.user_id, "missed")}>Ausente</Button>
                          <Button size="sm" variant="outline" onClick={() => updateParticipant(participant.user_id, "excused")}>Justificar</Button>
                        </div>
                      </div>
                    ))}
                  </div>
                </>
              )}
            </Card>
          </section>
        </>
      )}
    </Layout>
  );
}
