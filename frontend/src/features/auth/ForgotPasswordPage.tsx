import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Alert, Button, Card, Input } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { forgotPassword, verifyPasswordCode } from "../../lib/api";

export function ForgotPasswordPage() {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [sent, setSent] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);
  async function submit(e: FormEvent) { e.preventDefault(); if (!sent) { const r = await forgotPassword(email); setMsg(r.message); setSent(true); return; } const r = await verifyPasswordCode(email, code); navigate(`/reset-password?email=${encodeURIComponent(email)}&token=${encodeURIComponent(r.reset_token)}`); }
  return <AuthLayout><Card className="auth-card"><h2><strong>Recuperar conta</strong></h2><br/><form className="form-stack" onSubmit={submit}><label>Email<Input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></label>{sent ? <label>Código<Input value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} required /></label> : null}{msg ? <Alert>{msg}</Alert> : null}<Button>{sent ? "Validar código" : "Enviar código"}</Button></form><div className="auth-links"><Link to="/login">Voltar</Link></div></Card></AuthLayout>;
}
