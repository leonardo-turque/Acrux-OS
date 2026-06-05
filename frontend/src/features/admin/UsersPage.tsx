import { FormEvent, useEffect, useState } from "react";
import { Alert, Badge, Button, Card, EmptyState, InstitutionalEmailInput, PageHeader, PasswordInput, PasswordRequirements } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { internalListUsers, updateUserEmailAsAdmin, updateUserPasswordAsAdmin, User } from "../../lib/api";
import { areaLabel } from "../../lib/areas";
import { roleLabel, statusLabel, statusTone } from "../../lib/status";
import { buildMemberEmail, emailLocalPartError, memberEmailLocalPart, normalizeEmailLocalPart, passwordMeetsMinimum, passwordStrengthMessage } from "../../lib/validation";

export function UsersPage() {
  const [items, setItems] = useState<User[]>([]);
  const [selected, setSelected] = useState<User | null>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    setLoading(true);
    try {
      const response = await internalListUsers();
      setItems(response.items);
      if (selected) setSelected(response.items.find((item) => item.id === selected.id) ?? null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao carregar usuários.");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(); }, []);

  function select(user: User) {
    setSelected(user);
    setEmail(memberEmailLocalPart(user.email));
    setPassword("");
    setConfirm("");
    setMessage(null);
    setError(null);
  }

  async function saveEmail(event: FormEvent) {
    event.preventDefault();
    if (!selected) return;
    const emailError = emailLocalPartError(email);
    if (emailError) {
      setError(emailError);
      return;
    }
    try {
      await updateUserEmailAsAdmin(selected.id, buildMemberEmail(email));
      setMessage("Email do usuário alterado.");
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao alterar email.");
    }
  }

  async function savePassword(event: FormEvent) {
    event.preventDefault();
    if (!selected) return;
    if (!passwordMeetsMinimum(password)) {
      setError(passwordStrengthMessage(password) ?? "A senha não atende aos requisitos.");
      return;
    }
    if (password !== confirm) {
      setError("As senhas não coincidem.");
      return;
    }
    try {
      await updateUserPasswordAsAdmin(selected.id, password, confirm);
      setPassword("");
      setConfirm("");
      setMessage("Senha do usuário alterada.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao alterar senha.");
    }
  }

  return (
    <AdminLayout>
      <PageHeader eyebrow="Usuários" title="Usuários aprovados" subtitle="Perfil, facial, vínculo, status de acesso e credenciais editáveis." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <Card>
        {loading ? <EmptyState title="Carregando usuários" text="Consultando os perfis aprovados." /> : items.length === 0 ? <EmptyState title="Nenhum usuário" text="Usuários aprovados aparecerão aqui." /> : (
          <div className="table-list">
            {items.map((u) => (
              <button type="button" className="table-row clickable-row" key={u.id} onClick={() => select(u)}>
                <strong>{u.full_name}</strong>
                <span>{u.email}</span>
                <Badge tone="info">{areaLabel(u.area)}</Badge>
                <Badge tone={statusTone(u.status)}>{statusLabel(u.status)}</Badge>
                <span>{roleLabel(u.role)}</span>
                <Badge tone={u.face_enrolled ? "success" : "warning"}>{u.face_enrolled ? "Facial cadastrada" : "Sem facial"}</Badge>
              </button>
            ))}
          </div>
        )}
      </Card>
      {selected ? (
        <Card>
          <div className="page-header">
            <div>
              <p className="eyebrow">Perfil selecionado</p>
              <h2>{selected.full_name}</h2>
            </div>
            <Button variant="ghost" onClick={() => setSelected(null)}>Fechar</Button>
          </div>
          <div className="detail-grid">
            <p><span>Email</span><strong>{selected.email}</strong></p>
            <p><span>Telefone</span><strong>{selected.phone}</strong></p>
            <p><span>Área principal</span><strong>{areaLabel(selected.area)}</strong></p>
            <p><span>Perfil</span><strong>{roleLabel(selected.role)}</strong></p>
            <p><span>Status</span><strong>{statusLabel(selected.status)}</strong></p>
            <p><span>Facial</span><strong>{selected.face_enrolled ? "Cadastrada" : "Não cadastrada"}</strong></p>
            <p><span>Criado em</span><strong>{new Date(selected.created_at).toLocaleDateString("pt-BR")}</strong></p>
            <p><span>Responsável</span><strong>{selected.responsible_full_name || "Não informado"}</strong></p>
          </div>
          <div className="admin-edit-grid">
            <form className="form-stack" onSubmit={saveEmail}>
              <h3>Alterar email</h3>
              <InstitutionalEmailInput label="Novo usuário institucional" value={email} onChange={(event) => setEmail(normalizeEmailLocalPart(event.target.value))} required />
              <Button>Salvar email</Button>
            </form>
            <form className="form-stack" onSubmit={savePassword}>
              <h3>Redefinir senha</h3>
              <PasswordInput label="Nova senha" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Crie uma senha segura" autoComplete="new-password" required />
              <PasswordInput label="Confirmar senha" value={confirm} onChange={(event) => setConfirm(event.target.value)} placeholder="Repita a senha" autoComplete="new-password" required />
              <PasswordRequirements password={password} />
              <Button>Salvar senha</Button>
            </form>
          </div>
        </Card>
      ) : null}
    </AdminLayout>
  );
}
