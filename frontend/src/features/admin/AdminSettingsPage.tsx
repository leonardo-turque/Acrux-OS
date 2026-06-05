import { FormEvent, useEffect, useState } from "react";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Badge, Button, Card, ConfirmDialog, InstitutionalEmailInput, PageHeader, PasswordInput, PasswordRequirements } from "../../components/ui";
import { AdminLayout } from "../../layouts/AdminLayout";
import { deleteAdminFacial, internalAdminMe, saveAdminFacial, updateAdminEmail, updateAdminPassword } from "../../lib/api";
import { useAuth } from "../../lib/auth";
import { buildMemberEmail, emailLocalPartError, memberEmailLocalPart, normalizeEmailLocalPart, passwordMeetsMinimum, passwordStrengthMessage } from "../../lib/validation";

export function AdminSettingsPage() {
  const auth = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [hasFacial, setHasFacial] = useState(false);
  const [facialOpen, setFacialOpen] = useState(false);
  const [confirmRemoveFacial, setConfirmRemoveFacial] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function load() {
    try {
      const profile = await internalAdminMe();
      setEmail(memberEmailLocalPart(profile.email));
      setHasFacial(profile.hasFacial);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao carregar perfil administrativo.");
    }
  }

  useEffect(() => { load(); }, []);

  async function saveEmail(event: FormEvent) {
    event.preventDefault();
    const emailError = emailLocalPartError(email);
    if (emailError) {
      setError(emailError);
      return;
    }
    try {
      await updateAdminEmail(buildMemberEmail(email));
      await auth.refresh();
      setMessage("Email administrativo alterado.");
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao alterar email.");
    }
  }

  async function savePassword(event: FormEvent) {
    event.preventDefault();
    if (!passwordMeetsMinimum(password)) {
      setError(passwordStrengthMessage(password) ?? "A senha não atende aos requisitos.");
      return;
    }
    if (password !== confirm) {
      setError("As senhas não coincidem.");
      return;
    }
    try {
      await updateAdminPassword(password, confirm);
      setPassword("");
      setConfirm("");
      setMessage("Senha administrativa alterada.");
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao alterar senha.");
    }
  }

  async function saveFacial(imageBase64: string) {
    await saveAdminFacial(imageBase64);
    setHasFacial(true);
    setMessage("Facial administrativa cadastrada.");
    setError(null);
  }

  async function removeFacial() {
    try {
      await deleteAdminFacial();
      setHasFacial(false);
      setMessage("Facial administrativa removida.");
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao remover facial.");
    }
  }

  return (
    <AdminLayout>
      <PageHeader eyebrow="Meu perfil" title="Perfil administrativo" subtitle="Atualize credenciais e mantenha a facial administrativa cadastrada." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <div className="admin-edit-grid">
        <Card>
          <h3>Alterar email</h3>
          <form className="form-stack" onSubmit={saveEmail}>
            <InstitutionalEmailInput label="Usuário administrativo" value={email} onChange={(event) => setEmail(normalizeEmailLocalPart(event.target.value))} required />
            <Button>Salvar email</Button>
          </form>
        </Card>
        <Card>
          <h3>Alterar senha</h3>
          <form className="form-stack" onSubmit={savePassword}>
            <PasswordInput label="Nova senha" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Crie uma senha segura" autoComplete="new-password" required />
            <PasswordInput label="Confirmar senha" value={confirm} onChange={(event) => setConfirm(event.target.value)} placeholder="Repita a senha" autoComplete="new-password" required />
            <PasswordRequirements password={password} />
            <Button>Salvar senha</Button>
          </form>
        </Card>
      </div>
      <Card>
        <div className="page-header">
          <div>
            <h3>Facial administrativa</h3>
            <p>Use uma captura atualizada para proteger as operações sensíveis da administração.</p>
          </div>
          <Badge tone={hasFacial ? "success" : "warning"}>{hasFacial ? "Cadastrada" : "Pendente"}</Badge>
        </div>
        <div className="action-row">
          <Button onClick={() => setFacialOpen(true)}>{hasFacial ? "Alterar facial" : "Cadastrar facial"}</Button>
          {hasFacial ? <Button variant="danger" onClick={() => setConfirmRemoveFacial(true)}>Remover facial</Button> : null}
        </div>
      </Card>
      {confirmRemoveFacial ? (
        <ConfirmDialog
          title="Remover facial administrativa"
          description="A administração perderá a facial cadastrada até que uma nova captura seja feita."
          confirmLabel="Remover facial"
          onConfirm={() => {
            setConfirmRemoveFacial(false);
            void removeFacial();
          }}
          onClose={() => setConfirmRemoveFacial(false)}
        />
      ) : null}
      <FacialVerificationModal
        open={facialOpen}
        title={hasFacial ? "Alterar facial administrativa" : "Cadastrar facial administrativa"}
        actionLabel={hasFacial ? "Atualizar facial" : "Cadastrar facial"}
        onCapture={saveFacial}
        onClose={() => setFacialOpen(false)}
      />
    </AdminLayout>
  );
}
