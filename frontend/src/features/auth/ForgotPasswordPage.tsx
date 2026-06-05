import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Alert, Button, Card, Input, InstitutionalEmailInput } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { forgotPassword, verifyPasswordCode } from "../../lib/api";
import { buildMemberEmail, emailLocalPartError, normalizeEmailLocalPart } from "../../lib/validation";

export function ForgotPasswordPage() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [resending, setResending] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError(null);
    setFieldError(null);
    const localError = emailLocalPartError(email);
    if (localError) {
      setFieldError(localError);
      return;
    }
    const fullEmail = buildMemberEmail(email);
    setLoading(true);
    try {
      if (!sent) {
        await forgotPassword(fullEmail);
        setMsg("Enviamos um código de verificação para o e-mail informado.");
        setSent(true);
        return;
      }
      const r = await verifyPasswordCode(fullEmail, code);
      navigate(`/reset-password?email=${encodeURIComponent(fullEmail)}&token=${encodeURIComponent(r.reset_token)}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.");
    } finally {
      setLoading(false);
    }
  }

  async function resendCode() {
    setError(null);
    setFieldError(null);
    setMsg(null);
    const localError = emailLocalPartError(email);
    if (localError) {
      setFieldError(localError);
      return;
    }
    setResending(true);
    try {
      await forgotPassword(buildMemberEmail(email));
      setMsg("Enviamos um novo código para o seu e-mail.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.");
    } finally {
      setResending(false);
    }
  }

  return (
    <AuthLayout>
      <Card className="auth-card">
        <p className="eyebrow">Recuperação</p>
        <h2>Recuperar conta</h2>
        <p className="subtitle">Informe seu usuário institucional para receber o código de recuperação.</p>
        <form className="form-stack" onSubmit={submit}>
          <InstitutionalEmailInput label="Usuário" value={email} onChange={(e) => setEmail(normalizeEmailLocalPart(e.target.value))} required error={fieldError ?? undefined} />
          {sent ? <Input label="Código recebido" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} required /> : null}
          {msg ? <Alert>{msg}</Alert> : null}
          {error ? <Alert tone="danger">{error}</Alert> : null}
          <div className="action-row">
            <Button loading={loading}>{sent ? "Validar código" : "Enviar código"}</Button>
            {sent ? <Button type="button" variant="outline" loading={resending} onClick={resendCode}>Reenviar código</Button> : null}
          </div>
        </form>
        <div className="auth-links"><Link to="/login">Voltar</Link></div>
      </Card>
    </AuthLayout>
  );
}
