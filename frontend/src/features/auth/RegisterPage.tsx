import { FormEvent, useState } from "react";
import { Link } from "react-router-dom";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Button, Card, Input } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { registerFace, registerStart, verifyRegistrationEmail } from "../../lib/api";
import { messages } from "../../lib/copy";
import { cpfIsValid, formatBRPhone, formatCPF, phoneIsValid } from "../../lib/validation";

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

function emailIsValid(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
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
    if (!emailIsValid(form.email)) errors.email = "Email inválido.";
    if (!form.password) errors.password = "Informe a senha.";
    if (form.password !== form.password_confirmation) errors.password_confirmation = "As senhas não conferem.";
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
    if (validateUserStep()) setFormStep(2);
  }

  async function start(event: FormEvent) {
    event.preventDefault();
    setError(null);
    if (!validateResponsibleStep()) return;
    setLoading(true);
    try {
      const result = await registerStart(form);
      setToken(result.registration_token);
      setRegistrationId(result.registration_id);
      setPhase("face");
      setFaceOpen(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Falha no cadastro");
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
      setError(err instanceof Error ? err.message : "Código inválido");
    } finally {
      setLoading(false);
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
          <form className="form-stack two-col" onSubmit={continueToResponsible}>
            <Input label="Nome completo" value={form.full_name} onChange={(e) => update("full_name", e.target.value)} error={fieldErrors.full_name} required />
            <Input label="Data de nascimento" type="date" value={form.birth_date} onChange={(e) => update("birth_date", e.target.value)} error={fieldErrors.birth_date} required />
            <Input label="CPF" value={form.cpf} onChange={(e) => update("cpf", formatCPF(e.target.value))} error={fieldErrors.cpf} required />
            <Input label="Telefone" value={form.phone} onChange={(e) => update("phone", formatBRPhone(e.target.value))} placeholder="(11) 99999-9999" error={fieldErrors.phone} required />
            <Input label="Email" type="email" value={form.email} onChange={(e) => update("email", e.target.value)} error={fieldErrors.email} required />
            <Input label="Senha" type="password" value={form.password} onChange={(e) => update("password", e.target.value)} error={fieldErrors.password} required />
            <Input label="Confirmar senha" type="password" value={form.password_confirmation} onChange={(e) => update("password_confirmation", e.target.value)} error={fieldErrors.password_confirmation} required />
            <div className="action-row"><Button>Continuar</Button></div>
          </form>
        ) : null}

        {phase === "form" && formStep === 2 ? (
          <form className="form-stack two-col" onSubmit={start}>
            <Input label="Nome completo do responsável" value={form.responsibleFullName} onChange={(e) => update("responsibleFullName", e.target.value)} error={fieldErrors.responsibleFullName} required />
            <Input label="Email do responsável" type="email" value={form.responsibleEmail} onChange={(e) => update("responsibleEmail", e.target.value)} error={fieldErrors.responsibleEmail} required />
            <Input label="CPF do responsável" value={form.responsibleCPF} onChange={(e) => update("responsibleCPF", formatCPF(e.target.value))} error={fieldErrors.responsibleCPF} required />
            <Input label="Telefone do responsável" value={form.responsiblePhone} onChange={(e) => update("responsiblePhone", formatBRPhone(e.target.value))} placeholder="(11) 99999-9999" error={fieldErrors.responsiblePhone} required />
            <div className="action-row">
              <Button type="button" variant="outline" onClick={() => setFormStep(1)}>Voltar</Button>
              <Button loading={loading}>Enviar cadastro</Button>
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
            <p>Digite o código de 6 dígitos enviado para {form.email}. Em desenvolvimento, veja o log do backend.</p>
            <Input label="Código" value={code} onChange={(e) => setCode(e.target.value)} maxLength={6} required />
            <Button loading={loading}>Confirmar email</Button>
          </form>
        ) : null}
        {phase === "done" ? <Alert tone="success">{messages.registrationSent}</Alert> : null}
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
