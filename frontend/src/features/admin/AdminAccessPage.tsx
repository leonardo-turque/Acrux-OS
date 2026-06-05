import { useEffect, useState } from "react";
import { Alert, Badge, Button, Card, ConfirmDialog, EmptyState, Input, PageHeader, Skeleton } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { blockUser, deleteUser, listUsers, unblockUser, User } from "../../lib/api";
import { statusLabel, statusTone } from "../../lib/status";

export function AdminAccessPage() {
  const [users, setUsers] = useState<User[]>([]);
  const [reason, setReason] = useState("Bloqueio administrativo");
  const [loading, setLoading] = useState(true);
  const [pendingDelete, setPendingDelete] = useState<User | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setLoading(true);
    try {
      const data = await listUsers();
      setUsers(data.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao carregar usuários");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { void load(); }, []);

  async function block(id: string) {
    await blockUser(id, { reason });
    await load();
  }

  async function remove() {
    if (!pendingDelete) return;
    await deleteUser(pendingDelete.id);
    setPendingDelete(null);
    await load();
  }

  return (
    <AdminLayout>
      <PageHeader eyebrow="Acesso" title="Bloqueio e remoção" subtitle="Bloqueios impedem login, login facial e ponto. Exclusão é soft delete e exige confirmação." />
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <Card>
        <Input label="Motivo padrão de bloqueio" value={reason} onChange={(e) => setReason(e.target.value)} />
      </Card>
      <div className="table-list">
        {loading ? <Card><Skeleton lines={5} /></Card> : users.length === 0 ? <EmptyState title="Nenhum usuário aprovado" text="Usuários aprovados aparecerão para gestão de acesso." /> : users.map((user) => (
          <Card key={user.id} className="access-user-card">
            <div>
              <h3>{user.full_name}</h3>
              <p>{user.email}</p>
            </div>
            <Badge tone={statusTone(user.status)}>{statusLabel(user.status)}</Badge>
            <div className="action-row">
              <Button variant="danger" onClick={() => block(user.id)}>Bloquear</Button>
              <Button variant="ghost" onClick={() => void unblockUser(user.id).then(load)}>Desbloquear</Button>
              <Button variant="danger" onClick={() => setPendingDelete(user)}>Excluir acesso</Button>
            </div>
          </Card>
        ))}
      </div>
      {pendingDelete ? (
        <ConfirmDialog
          title="Excluir acesso"
          description={`O acesso de ${pendingDelete.full_name} será removido. Essa ação não apaga o histórico operacional.`}
          confirmLabel="Excluir acesso"
          onConfirm={() => void remove()}
          onClose={() => setPendingDelete(null)}
        />
      ) : null}
    </AdminLayout>
  );
}
