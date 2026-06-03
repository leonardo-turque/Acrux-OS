import { useEffect, useState } from "react";
import { Alert, Button, Card, Input, PageHeader } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { blockUser, deleteUser, listUsers, unblockUser, User } from "../../lib/api";

export function AdminAccessPage() {
  const [users, setUsers] = useState<User[]>([]); const [reason, setReason] = useState("Bloqueio administrativo"); const [error, setError] = useState<string | null>(null);
  async function load() { const data = await listUsers(); setUsers(data.items); }
  useEffect(() => { load().catch((err) => setError(err instanceof Error ? err.message : "Falha ao carregar usuários")); }, []);
  async function block(id: string) { await blockUser(id, { reason }); await load(); }
  async function remove(id: string) { await deleteUser(id); await load(); }
  return <AdminLayout><PageHeader eyebrow="Acesso" title="Bloqueio e remoção" subtitle="Bloqueios impedem login, login facial e ponto. Exclusão é soft delete." />{error ? <Alert tone="danger">{error}</Alert> : null}<Card><label>Motivo padrão<Input value={reason} onChange={(e) => setReason(e.target.value)} /></label></Card><div className="table-list">{users.map((user) => <Card key={user.id}><h3>{user.full_name}</h3><p>{user.email}</p><div className="action-row"><Button variant="danger" onClick={() => block(user.id)}>Bloquear</Button><Button variant="ghost" onClick={() => unblockUser(user.id).then(load)}>Desbloquear</Button><Button variant="danger" onClick={() => remove(user.id)}>Excluir acesso</Button></div></Card>)}</div></AdminLayout>;
}
