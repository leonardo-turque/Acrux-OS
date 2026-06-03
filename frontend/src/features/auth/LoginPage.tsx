import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router-dom";
import { z } from "zod";
import { Alert, Button, Card, Input } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { login } from "../../lib/api";
import { useAuth } from "../../lib/auth";

const loginSchema = z.object({
  identifier: z.string().min(3, "Informe seu email ou CPF."),
  password: z.string().min(1, "Informe sua senha."),
});

type LoginForm = z.infer<typeof loginSchema>;

export function LoginPage() {
  const navigate = useNavigate();
  const auth = useAuth();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const { register, handleSubmit, formState: { errors } } = useForm<LoginForm>({
    defaultValues: { identifier: "", password: "" },
  });

  async function onSubmit(values: LoginForm) {
    const parsed = loginSchema.safeParse(values);
    if (!parsed.success) return;
    setLoading(true);
    setError(null);
    try {
      const result = await login(parsed.data);
      await auth.refresh();
      navigate(result.redirect_to);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não encontramos sua conta. Verifique os dados e tente novamente.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthLayout>
      <Card className="auth-card">
        <p className="eyebrow">Acesso seguro</p>
        <h2>Entrar no Sirius OS</h2>
        <form onSubmit={handleSubmit(onSubmit)} className="form-stack">
          <Input label="Email ou CPF" autoComplete="username" required error={errors.identifier?.message} {...register("identifier")} />
          <Input label="Senha" type="password" autoComplete="current-password" required error={errors.password?.message} {...register("password")} />
          {error ? <Alert tone="danger">{error}</Alert> : null}
          <Button loading={loading}>Entrar</Button>
        </form>
        <div className="auth-links">
          <Link to="/login/face">Entrar com reconhecimento facial</Link>
          <Link to="/register">Criar conta</Link>
          <Link to="/forgot-password">Esqueci minha senha</Link>
        </div>
      </Card>
    </AuthLayout>
  );
}
