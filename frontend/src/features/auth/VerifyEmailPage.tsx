import { Link } from "react-router-dom";
import { Card } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
export function VerifyEmailPage() { return <AuthLayout><Card className="auth-card"><h2>Verificação de email</h2><p className="subtitle">A verificação acontece na etapa final do cadastro. Se você já começou o cadastro, retorne à aba anterior.</p><Link to="/register">Iniciar cadastro</Link></Card></AuthLayout>; }
