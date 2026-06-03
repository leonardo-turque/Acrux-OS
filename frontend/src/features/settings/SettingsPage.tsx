import { FormEvent, useState } from "react";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Button, Card, Input, PageHeader } from "../../components/ui";
import { DashboardLayout } from "../../layouts/DashboardLayout";
import { changeEmailStart, changeEmailVerify, changePassword } from "../../lib/api";

export function SettingsPage() {
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [mode, setMode] = useState<"email" | "password" | null>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  function startEmail(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setMode("email");
  }

  async function verifyEmail(event: FormEvent) {
    event.preventDefault();
    try {
      await changeEmailVerify({ email, code });
      setMessage("Email alterado.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Código inválido");
    }
  }

  function requestPassword(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (password !== confirm) {
      setError("Senhas não conferem.");
      return;
    }
    setMode("password");
  }

  async function onFace(imageBase64: string) {
    if (mode === "email") {
      await changeEmailStart({ email, image_base64: imageBase64 });
      setMessage("Código enviado para o novo email.");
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
  }

  return (
    <DashboardLayout>
      <PageHeader eyebrow="Conta" title="Configurações" subtitle="Apenas email e senha podem ser alterados. Ambos exigem reconhecimento facial." />
      {message ? <Alert tone="success">{message}</Alert> : null}
      {error ? <Alert tone="danger">{error}</Alert> : null}
      <Card>
        <h3>Alterar email</h3>
        <form className="form-stack" onSubmit={startEmail}>
          <Input label="Novo email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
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
          <Input label="Nova senha" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          <Input label="Confirmar senha" type="password" value={confirm} onChange={(e) => setConfirm(e.target.value)} required />
          <Button>Validar rosto e alterar senha</Button>
        </form>
      </Card>
      <FacialVerificationModal
        open={mode !== null}
        title={mode === "email" ? "Confirmar alteração de email" : "Confirmar alteração de senha"}
        description="Reconhecimento facial exigido para proteger ações sensíveis da conta."
        actionLabel="Confirmar identidade"
        onCapture={onFace}
        onClose={() => setMode(null)}
      />
    </DashboardLayout>
  );
}
