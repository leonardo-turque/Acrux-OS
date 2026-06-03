import { FormEvent, useEffect, useState } from "react";
import { Alert, Button, Card, EmptyState, Input, PageHeader, Select } from "../../components/ui";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { Area, listAreaMembers, listManagedAreas, updateMinimumHours, User } from "../../lib/api";
import { areaLabel } from "../../lib/areas";

const id = (area: Area) => area.ID ?? area.id ?? "";
const label = (area: Area) => areaLabel(area.Slug ?? area.slug ?? area.Name ?? area.name ?? "Área");

export function ManagerMembersPage() {
  const [areas, setAreas] = useState<Area[]>([]);
  const [areaId, setAreaId] = useState("");
  const [members, setMembers] = useState<User[]>([]);
  const [editing, setEditing] = useState<Record<string, string>>({});
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function loadMembers(nextArea = areaId) {
    if (!nextArea) {
      setMembers([]);
      return;
    }
    const data = await listAreaMembers(nextArea);
    setMembers(data.items);
    setEditing(Object.fromEntries(data.items.map((user) => [user.id, String(user.minimum_hours ?? 0)])));
  }

  useEffect(() => {
    listManagedAreas()
      .then((data) => {
        setAreas(data.items);
        const first = data.items[0];
        if (first) {
          const firstID = id(first);
          setAreaId(firstID);
          return loadMembers(firstID);
        }
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar áreas gerenciadas"));
  }, []);

  useEffect(() => { loadMembers().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar membros")); }, [areaId]);

  async function saveMinimum(event: FormEvent, user: User) {
    event.preventDefault();
    setError(null);
    setMessage(null);
    const minimum = Number(editing[user.id] ?? 0);
    if (!Number.isFinite(minimum) || minimum < 0) {
      setError("Informe um mínimo semanal válido.");
      return;
    }
    await updateMinimumHours(areaId, user.id, minimum);
    setMessage("Mínimo semanal atualizado.");
    await loadMembers();
  }

  return (
    <DashboardLayout>
      <PageHeader eyebrow="Gestão de membros" title="Membros da área" subtitle="Somente áreas em que você é gestor aparecem aqui. Período das metas: semanal." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      {areas.length === 0 ? <EmptyState title="Nenhuma área gerenciada" text="Você não possui gestão de membros em nenhuma área." /> : (
        <>
          <Card>
            <Select label="Área gerenciada" value={areaId} onChange={(e) => setAreaId(e.target.value)}>
              {areas.map((area) => <option key={id(area)} value={id(area)}>{label(area)}</option>)}
            </Select>
          </Card>
          <div className="table-list">
            {members.map((user) => {
              const behind = user.requirement_status === "behind";
              return (
                <Card key={user.id} className={behind ? "member-behind" : ""}>
                  <div className="member-row">
                    <div>
                      <h3>{user.full_name}</h3>
                      <p>{user.email}</p>
                      <p>{user.phone}</p>
                    </div>
                    <div>
                      <p><strong>Horas semanais</strong><span>{Number(user.hours_worked ?? 0).toFixed(1)}h realizadas</span></p>
                      <p><strong>Mínimo</strong><span>{Number(user.minimum_hours ?? 0).toFixed(1)}h</span></p>
                      <p><strong>Saldo</strong><span>{behind ? `Faltam ${Number(user.hours_missing ?? 0).toFixed(1)}h` : "Em dia"}</span></p>
                    </div>
                    <form className="minimum-form" onSubmit={(event) => saveMinimum(event, user)}>
                      <Input label="Mínimo semanal" type="number" min="0" step="0.5" value={editing[user.id] ?? "0"} onChange={(event) => setEditing((current) => ({ ...current, [user.id]: event.target.value }))} />
                      <Button>Salvar mínimo</Button>
                    </form>
                  </div>
                </Card>
              );
            })}
          </div>
        </>
      )}
    </DashboardLayout>
  );
}
