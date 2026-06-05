import { FormEvent, useState } from "react";
import { Link } from "react-router-dom";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Button, Card, Input, InstitutionalEmailInput, PasswordInput, PasswordRequirements } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { registerFace, registerStart, resendRegistrationEmail, verifyRegistrationEmail } from "../../lib/api";
import { messages } from "../../lib/copy";
import { buildMemberEmail, cpfIsValid, emailIsValid, emailLocalPartError, formatBRPhone, formatCPF, normalizeEmailLocalPart, passwordMeetsMinimum, passwordStrengthMessage, phoneIsValid } from "../../lib/validation";

type RegisterForm = {
  full_name: string;
  birth_date: string;
  cpf: string;
  phone: string;
  email: string;
  password: string;
  password_confirmation: string;
  responsibleFullName: string;
  responsibleEmail: string;
  responsibleCPF: string;
  responsiblePhone: string;
};

type FieldErrors = Partial<Record<keyof RegisterForm, string>>;
type Phase = "form" | "face" | "email" | "done";

const initialForm: RegisterForm = {
  full_name: "",
  birth_date: "",
  cpf: "",
  phone: "",
  email: "",
  password: "",
  password_confirmation: "",
  responsibleFullName: "",
  responsibleEmail: "",
  responsibleCPF: "",
  responsiblePhone: "",
};

function hasFullName(value: string) {
  return value.trim().length >= 5 && value.trim().split(/\s+/).length >= 2;
}

export function RegisterPage() {
  const [formStep, setFormStep] = useState<1 | 2>(1);
  const [phase, setPhase] = useState<Phase>("form");
  const [faceOpen, setFaceOpen] = useState(false);
  const [token, setToken] = useState("");
  const [registrationId, setRegistrationId] = useState("");
  const [code, setCode] = useState("");
  const [form, setForm] = useState<RegisterForm>(initialForm);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [loading, setLoading] = useState(false);
  const [resendingCode, setResendingCode] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  function update<K extends keyof RegisterForm>(key: K, value: RegisterForm[K]) {
    setForm((current) => ({ ...current, [key]: value }));
    setFieldErrors((current) => ({ ...current, [key]: undefined }));
  }

  function validateUserStep() {
    const errors: FieldErrors = {};
    if (!hasFullName(form.full_name)) errors.full_name = "Informe nome e sobrenome.";
    if (!form.birth_date) errors.birth_date = "Informe a data de nascimento.";
    if (!cpfIsValid(form.cpf)) errors.cpf = "CPF inválido.";
    if (!phoneIsValid(form.phone)) errors.phone = "Telefone inválido.";
    const emailError = emailLocalPartError(form.email);
    if (emailError) errors.email = emailError;
    if (!form.password) errors.password = "Informe a senha.";
    if (form.password && !passwordMeetsMinimum(form.password)) errors.password = passwordStrengthMessage(form.password) ?? "A senha não atende aos requisitos.";
    if (!form.password_confirmation) errors.password_confirmation = "Confirme sua senha.";
    if (form.password_confirmation && form.password !== form.password_confirmation) errors.password_confirmation = "As senhas não coincidem.";
    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  }

  function validateResponsibleStep() {
    const errors: FieldErrors = {};
    if (!hasFullName(form.responsibleFullName)) errors.responsibleFullName = "Informe nome e sobrenome do responsável.";
    if (!emailIsValid(form.responsibleEmail)) errors.responsibleEmail = "Email do responsável inválido.";
    if (!cpfIsValid(form.responsibleCPF)) errors.responsibleCPF = "CPF do responsável inválido.";
    if (!phoneIsValid(form.responsiblePhone)) errors.responsiblePhone = "Telefone do responsável inválido.";
    setFieldErrors(errors);
    return Object.keys(errors).length === 0;
  }

  function continueToResponsible(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setNotice(null);
    if (validateUserStep()) setFormStep(2);
  }

  async function start(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (!validateResponsibleStep()) return;
    setLoading(true);
    try {
      const result = await registerStart({ ...form, email: buildMemberEmail(form.email) });
      setToken(result.registration_token);
      setRegistrationId(result.registration_id);
      setPhase("face");
      setFaceOpen(true);
      setNotice(result.message ?? "Enviamos um código de verificação para o e-mail informado.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.");
    } finally {
      setLoading(false);
    }
  }

  async function sendFace(imageBase64: string) {
    await registerFace({ registration_token: token, image_base64: imageBase64 });
    setFaceOpen(false);
    setPhase("email");
  }

  async function verify(event: FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await verifyRegistrationEmail({ registration_token: token, code });
      setPhase("done");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Código inválido ou expirado. Confira o código recebido ou solicite um novo envio.");
    } finally {
      setLoading(false);
    }
  }

  async function resendCode() {
    setResendingCode(true);
    setError(null);
    setNotice(null);
    try {
      await resendRegistrationEmail({ registration_token: token });
      setNotice("Enviamos um novo código para o seu e-mail.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Não foi possível enviar o código neste momento. Verifique se o e-mail informado está correto e tente novamente.");
    } finally {
      setResendingCode(false);
    }
  }

  return (
    <AuthLayout>
      <Card className="auth-card wide">
        <p className="eyebrow">Cadastro</p>
        <h2>Criar conta</h2>
        {phase === "form" ? <p className="subtitle">Etapa {formStep} de 2</p> : null}
        {registrationId && phase !== "form" ? <p className="subtitle">Solicitação {registrationId.slice(0, 8)}</p> : null}

        {phase === "form" && formStep === 1 ? (
          <form className="form-stack" onSubmit={continueToResponsible}>
            <div className="auth-stepper" aria-label="Etapas do cadastro">
              <span className="is-active">1. Dados do usuário</span>
              <span>2. Responsável</span>
            </div>
            <section className="auth-section">
              <h3>Dados do usuário</h3>
              <div className="form-stack two-col">
                <Input label="Nome completo" value={form.full_name} onChange={(e) => update("full_name", e.target.value)} error={fieldErrors.full_name} required />
                <Input label="Data de nascimento" type="date" value={form.birth_date} onChange={(e) => update("birth_date", e.target.value)} error={fieldErrors.birth_date} required />
                <Input label="CPF" value={form.cpf} onChange={(e) => update("cpf", formatCPF(e.target.value))} error={fieldErrors.cpf} required />
                <Input label="Telefone" value={form.phone} onChange={(e) => update("phone", formatBRPhone(e.target.value))} placeholder="(11) 99999-9999" error={fieldErrors.phone} required />
              </div>
            </section>
            <section className="auth-section">
              <h3>E-mail institucional</h3>
              <InstitutionalEmailInput label="Usuário institucional" value={form.email} onChange={(e) => update("email", normalizeEmailLocalPart(e.target.value))} placeholder="Usuário de E-mail" error={fieldErrors.email} required />
            </section>
            <section className="auth-section">
              <h3>Senha de acesso</h3>
              <div className="form-stack two-col">
                <PasswordInput label="Senha" value={form.password} onChange={(e) => update("password", e.target.value)} placeholder="Crie uma senha segura" autoComplete="new-password" error={fieldErrors.password} required />
                <PasswordInput label="Confirmar senha" value={form.password_confirmation} onChange={(e) => update("password_confirmation", e.target.value)} placeholder="Repita a senha" autoComplete="new-password" error={fieldErrors.password_confirmation} required />
                <div className="full-span"><PasswordRequirements password={form.password} /></div>
              </div>
            </section>
            <div className="action-row"><Button size="lg">Continuar</Button></div>
          </form>
        ) : null}

        {phase === "form" && formStep === 2 ? (
          <form className="form-stack" onSubmit={start}>
            <div className="auth-stepper" aria-label="Etapas do cadastro">
              <span>1. Dados do usuário</span>
              <span className="is-active">2. Responsável</span>
            </div>
            <section className="auth-section">
              <h3>Dados do responsável</h3>
              <div className="form-stack two-col">
                <Input label="Nome completo do responsável" value={form.responsibleFullName} onChange={(e) => update("responsibleFullName", e.target.value)} error={fieldErrors.responsibleFullName} required />
                <Input label="Email do responsável" type="email" value={form.responsibleEmail} onChange={(e) => update("responsibleEmail", e.target.value)} error={fieldErrors.responsibleEmail} required />
                <Input label="CPF do responsável" value={form.responsibleCPF} onChange={(e) => update("responsibleCPF", formatCPF(e.target.value))} error={fieldErrors.responsibleCPF} required />
                <Input label="Telefone do responsável" value={form.responsiblePhone} onChange={(e) => update("responsiblePhone", formatBRPhone(e.target.value))} placeholder="(11) 99999-9999" error={fieldErrors.responsiblePhone} required />
              </div>
            </section>
            <div className="action-row">
              <Button type="button" variant="outline" onClick={() => setFormStep(1)}>Voltar</Button>
              <Button size="lg" loading={loading}>Enviar cadastro</Button>
            </div>
          </form>
        ) : null}

        {phase === "face" ? (
          <div className="form-stack">
            <Alert tone="info">Dados recebidos. Agora cadastre seu reconhecimento facial para proteger sua conta.</Alert>
            <Button onClick={() => setFaceOpen(true)}>Abrir reconhecimento facial</Button>
          </div>
        ) : null}
        {phase === "email" ? (
          <form className="form-stack" onSubmit={verify}>
            <p>Enviamos um código de verificação para o e-mail informado. Digite o código recebido para continuar.</p>
            <Input label="Código" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} required />
            <div className="action-row">
              <Button loading={loading}>Confirmar email</Button>
              <Button type="button" variant="outline" loading={resendingCode} onClick={resendCode}>Reenviar código</Button>
            </div>
          </form>
        ) : null}
        {phase === "done" ? <Alert tone="success">{messages.registrationSent}</Alert> : null}
        {notice ? <Alert tone="success">{notice}</Alert> : null}
        {error ? <Alert tone="danger">{error}</Alert> : null}
        <div className="auth-links"><Link to="/login">Voltar ao login</Link></div>
      </Card>
      <FacialVerificationModal
        open={faceOpen}
        title="Cadastro facial"
        description="Centralize seu rosto para vincular a biometria à solicitação de cadastro."
        actionLabel="Capturar rosto"
        onCapture={sendFace}
        onClose={() => setFaceOpen(false)}
      />
    </AuthLayout>
  );
}
