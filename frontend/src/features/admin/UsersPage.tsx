import { useEffect, useState } from "react";
import { Badge, Card, EmptyState, PageHeader } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { listUsers, User } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { roleLabel, statusLabel, statusTone } from "../../lib/status";

export function UsersPage() {
  const [items, setItems] = useState<User[]>([]);
  useEffect(() => { listUsers().then((r) => setItems(r.items)); }, []);
  return (
    <AdminLayout>
      <PageHeader eyebrow="Usuários" title="Usuários aprovados" subtitle="Membros, gestores, áreas e status de acesso." />
      <Card>
        {items.length === 0 ? <EmptyState title="Nenhum usuário" text="Usuários aprovados aparecerão aqui." /> : (
          <div className="table-list">
            {items.map((u) => (
              <div className="table-row" key={u.id}>
                <strong>{u.full_name}</strong>
                <span>{u.email}</span>
                <span>{u.phone}</span>
                <Badge tone="info">{areaLabel(u.area)}</Badge>
                <Badge tone={statusTone(u.status)}>{statusLabel(u.status)}</Badge>
                <span>{roleLabel(u.role)}</span>
              </div>
            ))}
          </div>
        )}
      </Card>
    </AdminLayout>
  );
}
