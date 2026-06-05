import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router-dom";
import { z } from "zod";
import { Alert, Button, Card, InstitutionalEmailInput, PasswordInput } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { login } from "../../lib/api";
import { useAuth } from "../../lib/auth";
import { buildMemberEmail, emailLocalPartError, normalizeEmailLocalPart } from "../../lib/validation";

const loginSchema = z.object({
  identifier: z.string().min(1, "Informe seu usuário institucional."),
  password: z.string().min(1, "Informe sua senha."),
}).superRefine((values, ctx) => {
  const error = emailLocalPartError(values.identifier);
  if (error) {
    ctx.addIssue({ code: z.ZodIssueCode.custom, path: ["identifier"], message: error });
  }
});

type LoginForm = z.infer<typeof loginSchema>;

function loginErrorMessage(err: unknown) {
  const message = err instanceof Error ? err.message : "";
  if (/muitas tentativas/i.test(message)) return "Muitas tentativas. Aguarde alguns instantes e tente novamente.";
  if (/bloqueado|indisponível/i.test(message)) return message;
  return "Credenciais inválidas. Verifique os dados informados.";
}

export function LoginPage() {
  const navigate = useNavigate();
  const auth = useAuth();
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const { register, handleSubmit, setError: setFieldError, formState: { errors } } = useForm<LoginForm>({
    defaultValues: { identifier: "", password: "" },
    mode: "onTouched",
  });

  async function onSubmit(values: LoginForm) {
    const parsed = loginSchema.safeParse(values);
    if (!parsed.success) {
      for (const issue of parsed.error.issues) {
        const field = issue.path[0];
        if (field === "identifier" || field === "password") {
          setFieldError(field, { type: "manual", message: issue.message });
        }
      }
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const result = await login({ identifier: buildMemberEmail(parsed.data.identifier), password: parsed.data.password });
      await auth.refresh();
      navigate(result.redirect_to);
    } catch (err) {
      setError(loginErrorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthLayout>
      <Card className="auth-card login-panel">
        <h2>Entrar no Acrux OS</h2>

        <form onSubmit={handleSubmit(onSubmit)} className="form-stack">
          <InstitutionalEmailInput
            label="Usuário"
            autoComplete="username"
            placeholder="Usuário de E-mail"
            required
            error={errors.identifier?.message}
            {...register("identifier", {
              setValueAs: normalizeEmailLocalPart,
              required: "Informe seu usuário institucional.",
              validate: (value) => emailLocalPartError(value) ?? true,
            })}
          />
          <PasswordInput
            label="Senha"
            autoComplete="current-password"
            required
            error={errors.password?.message}
            {...register("password", { required: "Informe sua senha." })}
          />
          {error ? <Alert tone="danger">{error}</Alert> : null}
          <Button size="lg" loading={loading}>Entrar</Button>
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
