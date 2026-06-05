import { FormEvent, useEffect, useState } from "react";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Badge, Button, Card, ConfirmDialog, Input, InstitutionalEmailInput, PageHeader, PasswordInput, PasswordRequirements } from "../../components/ui";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { changeEmailStart, changeEmailVerify, changePassword, facialDeleteMe, facialEnroll, facialMe } from "../../lib/api";
import { buildMemberEmail, emailLocalPartError, normalizeEmailLocalPart, passwordMeetsMinimum, passwordStrengthMessage } from "../../lib/validation";

export function SettingsPage() {
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [mode, setMode] = useState<"email" | "password" | "facial" | null>(null);
  const [hasFacial, setHasFacial] = useState<boolean | null>(null);
  const [confirmRemoveFacial, setConfirmRemoveFacial] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    facialMe()
      .then((data) => setHasFacial(data.has_facial))
      .catch(() => setHasFacial(null));
  }, []);

  function startEmail(event: FormEvent) {
    event.preventDefault();
    setError(null);
    const emailError = emailLocalPartError(email);
    if (emailError) {
      setError(emailError);
      return;
    }
    setMode("email");
  }

  async function verifyEmail(event: FormEvent) {
    event.preventDefault();
    try {
      await changeEmailVerify({ email: buildMemberEmail(email), code });
      setMessage("E-mail alterado.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.");
    }
  }

  function requestPassword(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (!passwordMeetsMinimum(password)) {
      setError(passwordStrengthMessage(password) ?? "A senha não atende aos requisitos.");
      return;
    }
    if (password !== confirm) {
      setError("As senhas não coincidem.");
      return;
    }
    setMode("password");
  }

  async function onFace(imageBase64: string) {
    if (mode === "email") {
      await changeEmailStart({ email: buildMemberEmail(email), image_base64: imageBase64 });
      setMessage("Enviamos um código de verificação para o e-mail informado.");
      setMode(null);
      return;
    }
    if (mode === "password") {
      await changePassword({ password, password_confirmation: confirm, image_base64: imageBase64 });
      setPassword("");
      setConfirm("");
      setMessage("Senha alterada.");
      setMode(null);
    }
    if (mode === "facial") {
      await facialEnroll(imageBase64);
      setHasFacial(true);
      setMessage("Facial cadastrada.");
      setMode(null);
    }
  }

  async function removeFacial() {
    try {
      await facialDeleteMe();
      setHasFacial(false);
      setMessage("Facial removida.");
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha ao remover facial.");
    }
  }

  return (
    <DashboardLayout>
      <PageHeader eyebrow="Conta" title="Configurações" subtitle="Apenas email e senha podem ser alterados. Ambos exigem reconhecimento facial." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <Card>
        <h3>Alterar email</h3>
        <form className="form-stack" onSubmit={startEmail}>
          <InstitutionalEmailInput label="Novo usuário institucional" value={email} onChange={(e) => setEmail(normalizeEmailLocalPart(e.target.value))} required />
          <Button>Validar rosto e enviar código</Button>
        </form>
        <form className="form-stack" onSubmit={verifyEmail} style={{ marginTop: "1rem" }}>
          <Input label="Código recebido" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} required />
          <Button variant="outline">Confirmar email</Button>
        </form>
      </Card>
      <Card>
        <h3>Alterar senha</h3>
        <form className="form-stack" onSubmit={requestPassword}>
          <PasswordInput label="Nova senha" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="Crie uma senha segura" autoComplete="new-password" required />
          <PasswordInput label="Confirmar senha" value={confirm} onChange={(e) => setConfirm(e.target.value)} placeholder="Repita a senha" autoComplete="new-password" required />
          <PasswordRequirements password={password} />
          <Button>Validar rosto e alterar senha</Button>
        </form>
      </Card>
      <Card>
        <div className="page-header">
          <div>
            <h3>Reconhecimento facial</h3>
            <p>Mantenha sua facial atualizada para login, ponto e ações sensíveis da conta.</p>
          </div>
          <Badge tone={hasFacial ? "success" : "warning"}>{hasFacial ? "Cadastrada" : "Pendente"}</Badge>
        </div>
        <div className="action-row">
          <Button onClick={() => setMode("facial")}>{hasFacial ? "Atualizar facial" : "Cadastrar facial"}</Button>
          {hasFacial ? <Button variant="danger" onClick={() => setConfirmRemoveFacial(true)}>Remover facial</Button> : null}
        </div>
      </Card>
      {confirmRemoveFacial ? (
        <ConfirmDialog
          title="Remover reconhecimento facial"
          description="Você precisará cadastrar uma nova facial para usar login facial, ponto e ações sensíveis."
          confirmLabel="Remover facial"
          onConfirm={() => {
            setConfirmRemoveFacial(false);
            void removeFacial();
          }}
          onClose={() => setConfirmRemoveFacial(false)}
        />
      ) : null}
      <FacialVerificationModal
        open={mode !== null}
        title={mode === "email" ? "Confirmar alteração de email" : mode === "facial" ? "Cadastrar reconhecimento facial" : "Confirmar alteração de senha"}
        description="Reconhecimento facial exigido para proteger ações sensíveis da conta."
        actionLabel={mode === "facial" ? "Salvar facial" : "Confirmar identidade"}
        onCapture={onFace}
        onClose={() => setMode(null)}
      />
    </DashboardLayout>
  );
}
