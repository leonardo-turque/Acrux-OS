import { FormEvent, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { Alert, Button, Card, PasswordInput, PasswordRequirements } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { resetPassword } from "../../lib/api";
import { passwordMeetsMinimum, passwordStrengthMessage } from "../../lib/validation";

export function ResetPasswordPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const [password, setPassword] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [confirmationError, setConfirmationError] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setFieldError(null);
    setConfirmationError(null);
    if (!passwordMeetsMinimum(password)) {
      setFieldError(passwordStrengthMessage(password) ?? "A senha não atende aos requisitos.");
      return;
    }
    if (password !== confirmation) {
      setConfirmationError("As senhas não coincidem.");
      return;
    }
    setLoading(true);
    try {
      await resetPassword({ email: params.get("email") ?? "", reset_token: params.get("token") ?? "", password, password_confirmation: confirmation });
      navigate("/login");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível redefinir sua senha. Verifique os dados e tente novamente.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthLayout>
      <Card className="auth-card">
        <h2>Nova senha</h2>
        <form className="form-stack" onSubmit={submit}>
          <PasswordInput label="Senha" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Crie uma senha segura" autoComplete="new-password" error={fieldError ?? undefined} required />
          <PasswordInput label="Confirmar senha" value={confirmation} onChange={(event) => setConfirmation(event.target.value)} placeholder="Repita a senha" autoComplete="new-password" error={confirmationError ?? undefined} required />
          <PasswordRequirements password={password} />
          {error ? <Alert tone="danger">{error}</Alert> : null}
          <Button size="lg" loading={loading}>Redefinir senha</Button>
        </form>
        <div className="auth-links"><Link to="/login">Voltar</Link></div>
      </Card>
    </AuthLayout>
  );
}
