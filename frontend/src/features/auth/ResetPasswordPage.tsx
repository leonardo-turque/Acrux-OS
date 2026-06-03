import { FormEvent, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { Alert, Button, Card, Input } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { resetPassword } from "../../lib/api";

export function ResetPasswordPage() {
  const [params] = useSearchParams(); const navigate = useNavigate();
  const [password, setPassword] = useState(""); const [confirmation, setConfirmation] = useState(""); const [error, setError] = useState<string | null>(null);
  async function submit(e: FormEvent) { e.preventDefault(); setError(null); try { await resetPassword({ email: params.get("email") ?? "", reset_token: params.get("token") ?? "", password, password_confirmation: confirmation }); navigate("/login"); } catch (err) { setError(err instanceof Error ? err.message : "Falha ao redefinir senha"); } }
  return <AuthLayout><Card className="auth-card"><h2>Nova senha</h2><form className="form-stack" onSubmit={submit}><label>Senha<Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required /></label><label>Confirmar senha<Input type="password" value={confirmation} onChange={(e) => setConfirmation(e.target.value)} required /></label>{error ? <Alert tone="danger">{error}</Alert> : null}<Button>Redefinir senha</Button></form><div className="auth-links"><Link to="/login">Voltar</Link></div></Card></AuthLayout>;
}
