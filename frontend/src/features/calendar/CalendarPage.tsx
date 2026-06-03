import { FormEvent, useEffect, useState } from "react";
import { Alert, Badge, Button, Card, EmptyState, Input, PageHeader, Select } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Area, CalendarEvent, User, createCalendarEvent, listAreas, listCalendarEvents, listManagedAreas, listUsers } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { useAuth, usePermissions } from "../../lib/auth";
import { statusLabel, statusTone } from "../../lib/status";

const get = (item: unknown, ...keys: string[]) => keys.map((key) => (item as Record<string, unknown>)?.[key]).find((value) => value !== undefined && value !== null) as string | undefined;

export function CalendarPage() {
  const auth = useAuth();
  const permissions = usePermissions();
  const [areas, setAreas] = useState<Area[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [events, setEvents] = useState<CalendarEvent[]>([]);
  const [areaId, setAreaId] = useState("");
  const [targetType, setTargetType] = useState<"area" | "member">("area");
  const [targetUserId, setTargetUserId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [startsAt, setStartsAt] = useState("");
  const [endsAt, setEndsAt] = useState("");
  const [location, setLocation] = useState("");
  const [meetingUrl, setMeetingUrl] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);

  async function load() {
    const [areaData, eventData, userData] = await Promise.all([canCreate ? listManagedAreas() : listAreas(), listCalendarEvents(), canCreate ? listUsers() : Promise.resolve({ items: [] as User[] })]);
    setAreas(areaData.items);
    setEvents(eventData.items);
    setUsers(userData.items);
    if (!areaId && areaData.items[0]) setAreaId(get(areaData.items[0], "ID", "id") ?? "");
    if (!targetUserId && userData.items[0]) setTargetUserId(userData.items[0].id);
  }

  useEffect(() => { load().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar calendário")); }, []);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setMessage(null);
    if (targetType === "member" && !targetUserId) {
      setError("Selecione um membro.");
      return;
    }
    try {
      await createCalendarEvent({
        title,
        description,
        areaId,
        targetType,
        targetUserId: targetType === "member" ? targetUserId : undefined,
        startsAt: new Date(startsAt).toISOString(),
        endsAt: new Date(endsAt).toISOString(),
        location,
        meetingUrl: meetingUrl || null,
        event_type: targetType === "member" ? "individual" : "team",
      });
      setTitle("");
      setDescription("");
      setStartsAt("");
      setEndsAt("");
      setLocation("");
      setMeetingUrl("");
      setTargetType("area");
      setMessage("Evento criado com sucesso.");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao criar evento");
    }
  }

  const Layout = auth.kind === "admin" ? AdminLayout : DashboardLayout;
  const canCreate = permissions.isAdmin;

  return (
    <Layout>
      <PageHeader eyebrow="Calendário" title="Operação da equipe" subtitle="Eventos por área, compromissos atribuídos e dias obrigatórios." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      {canCreate ? (
        <Card>
          <h3>Criar evento</h3>
          <form className="form-stack two-col" onSubmit={submit}>
            <Select label="Área" value={areaId} onChange={(e) => setAreaId(e.target.value)}>
              {areas.map((area) => <option key={get(area, "ID", "id")} value={get(area, "ID", "id")}>{areaLabel(get(area, "Slug", "slug") ?? get(area, "Name", "name"))}</option>)}
            </Select>
            <Select label="Destino" value={targetType} onChange={(e) => setTargetType(e.target.value as "area" | "member")}>
              <option value="area">Área inteira</option>
              <option value="member">Membro específico</option>
            </Select>
            {targetType === "member" ? (
              <Select label="Membro" value={targetUserId} onChange={(e) => setTargetUserId(e.target.value)} required>
                {users.map((user) => <option key={user.id} value={user.id}>{user.full_name}</option>)}
              </Select>
            ) : null}
            <Input label="Título" value={title} onChange={(e) => setTitle(e.target.value)} required />
            <Input label="Início" type="datetime-local" value={startsAt} onChange={(e) => setStartsAt(e.target.value)} required />
            <Input label="Fim" type="datetime-local" value={endsAt} onChange={(e) => setEndsAt(e.target.value)} required />
            <Input label="Local" value={location} onChange={(e) => setLocation(e.target.value)} />
            <Input label="Link" value={meetingUrl} onChange={(e) => setMeetingUrl(e.target.value)} />
            <Input label="Descrição" value={description} onChange={(e) => setDescription(e.target.value)} />
            <div className="action-row"><Button>Criar evento</Button></div>
          </form>
        </Card>
      ) : null}
      <div className="table-list">
        {events.length === 0 ? <EmptyState title="Sem eventos" text="Nenhum evento encontrado para o período." /> : events.map((item) => (
          <Card key={get(item, "ID", "id")}>
            <p className="eyebrow">{areaLabel(get(item, "AreaSlug", "area_slug") ?? get(item, "AreaName", "area_name"))}</p>
            <h3>{get(item, "Title", "title")}</h3>
            <p className="text-muted">{get(item, "StartsAt", "starts_at") ? new Date(get(item, "StartsAt", "starts_at")!).toLocaleString("pt-BR") : "Sem data"}</p>
            <Badge tone={statusTone(get(item, "Status", "status"))}>{statusLabel(get(item, "Status", "status"))}</Badge>
            <p><strong>Destino</strong><span>{get(item, "TargetType", "target_type") === "member" ? "Evento individual" : "Evento da área"}</span></p>
            <p>{get(item, "Description", "description") || "Sem descrição."}</p>
            {get(item, "Location", "location") ? <p><strong>Local</strong><span>{get(item, "Location", "location")}</span></p> : null}
            {get(item, "MeetingURL", "meeting_url") ? <a href={get(item, "MeetingURL", "meeting_url")} target="_blank" rel="noreferrer">Abrir link do evento</a> : null}
          </Card>
        ))}
      </div>
    </Layout>
  );
}
