import { ScanFace, ShieldCheck, Users, Waypoints } from "lucide-react";
import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Badge, Button, Card } from "../../components/ui";
import { BrandMark } from "../../components/ui/BrandMark";
import { AuthLayout } from "../../layouts/AuthLayout";
import { faceLogin, systemStatus } from "../../lib/api";
import { useAuth } from "../../lib/auth";

type FacialServiceState = "checking" | "ready" | "offline";

const heroHighlights = [
  {
    icon: ScanFace,
    title: "Facial",
    text: "Login e ponto protegidos.",
  },
  {
    icon: Users,
    title: "Gestão",
    text: "Áreas, usuários e permissões.",
  },
  {
    icon: Waypoints,
    title: "Operação",
    text: "Eventos, relatórios e auditoria.",
  },
] as const;

export function FaceLoginPage() {
  const navigate = useNavigate();
  const auth = useAuth();
  const [open, setOpen] = useState(false);
  const [serviceState, setServiceState] = useState<FacialServiceState>("checking");

  useEffect(() => {
    let active = true;

    systemStatus()
      .then((status) => {
        if (!active) return;
        setServiceState(status.facial.ready ? "ready" : "offline");
      })
      .catch(() => {
        if (!active) return;
        setServiceState("offline");
      });

    return () => {
      active = false;
    };
  }, []);

  async function submit(imageBase64: string) {
    await faceLogin({ image_base64: imageBase64 });
    await auth.refresh();
    navigate("/dashboard");
  }

  const statusTone = serviceState === "ready" ? "success" : serviceState === "checking" ? "info" : "warning";
  const statusLabel = serviceState === "ready" ? "Facial pronto" : serviceState === "checking" ? "Verificando facial" : "Aguardando serviço facial";
  const canOpenModal = serviceState === "ready" && !open;

  return (
    <AuthLayout
      heroClassName="auth-hero-facial"
      hero={(
        <>
          <BrandMark />
          <Badge tone="info">Reconhecimento facial seguro</Badge>
          <div className="auth-hero-copy">
            <h1>Identidade segura para a operação RoboCEP.</h1>
            <p>Acesse o Acrux OS com validação facial rápida, segura e integrada à gestão operacional.</p>
          </div>
          <div className="auth-hero-metrics auth-hero-metrics-facial" aria-label="Recursos do sistema">
            {heroHighlights.map(({ icon: Icon, title, text }) => (
              <article className="auth-hero-feature-card" key={title}>
                <span className="auth-hero-feature-icon" aria-hidden="true">
                  <Icon size={18} />
                </span>
                <div>
                  <strong>{title}</strong>
                  <span>{text}</span>
                </div>
              </article>
            ))}
          </div>
        </>
      )}
    >
      <Card className="auth-card face-login-card">
        <div className="face-login-card-head">
          <Badge tone="info">RECONHECIMENTO FACIAL</Badge>
          <div className="face-login-status" aria-live="polite">
            <span>Status do serviço</span>
            <Badge tone={statusTone}>{statusLabel}</Badge>
          </div>
        </div>

        <div className="face-login-card-copy">
          <h2>Entrar com reconhecimento facial</h2>
          <p className="subtitle">O Acrux OS identifica usuários aprovados e ativos de forma segura.</p>
        </div>

        <div className="face-login-security-note" aria-hidden="true">
          <ShieldCheck size={18} />
          <span>Seu acesso será validado de forma segura pelo sistema facial.</span>
        </div>

        {serviceState === "checking" ? (
          <Alert tone="info">Estamos verificando a disponibilidade do reconhecimento facial antes de abrir a validação.</Alert>
        ) : null}
        {serviceState === "offline" ? (
          <Alert tone="warning">O reconhecimento facial está temporariamente indisponível. Use o login institucional enquanto o serviço é restabelecido.</Alert>
        ) : null}

        <div className="face-login-actions">
          <Button size="lg" disabled={!canOpenModal} onClick={() => setOpen(true)}>
            Abrir reconhecimento
          </Button>
          <Link className="face-login-link" to="/login">Usar usuário institucional e senha</Link>
        </div>
      </Card>

      <FacialVerificationModal
        open={open}
        title="Reconhecimento facial"
        description="Posicione seu rosto na área indicada para validar o acesso com segurança."
        actionLabel="Reconhecer e entrar"
        alternativeActionLabel="Usar login institucional"
        onAlternativeAction={() => navigate("/login")}
        onCapture={submit}
        onClose={() => setOpen(false)}
      />
    </AuthLayout>
  );
}
