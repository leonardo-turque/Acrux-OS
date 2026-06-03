import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { FacialVerificationModal } from "../../components/facial/FacialVerificationModal";
import { Alert, Badge, Button, Card } from "../../components/ui";
import { AuthLayout } from "../../layouts/AuthLayout";
import { faceLogin, systemStatus } from "../../lib/api";
import { useAuth } from "../../lib/auth";

export function FaceLoginPage() {
  const navigate = useNavigate();
  const auth = useAuth();
  const [open, setOpen] = useState(true);
  const [facialReady, setFacialReady] = useState(false);
  const [checked, setChecked] = useState(false);

  useEffect(() => {
    systemStatus()
      .then((status) => setFacialReady(status.facial.ready))
      .catch(() => setFacialReady(false))
      .finally(() => setChecked(true));
  }, []);

  async function submit(imageBase64: string) {
    await faceLogin({ image_base64: imageBase64 });
    await auth.refresh();
    navigate("/dashboard");
  }

  return (
    <AuthLayout>
      <Card className="auth-card">
        <p className="eyebrow">Reconhecimento facial</p>
        <h2>Entrar sem informar dados</h2>
        <p className="subtitle">O Sirius OS identifica automaticamente usuários aprovados e ativos.</p>
        <div className="action-row">
          <Badge tone={facialReady ? "success" : "warning"}>
            {checked ? (facialReady ? "Facial pronto" : "Facial iniciando") : "Verificando facial"}
          </Badge>
        </div>
        {!facialReady && checked ? <Alert tone="warning">O reconhecimento facial ainda está iniciando. Tente novamente em alguns segundos.</Alert> : null}
        <div className="action-row">
          <Button onClick={() => setOpen(true)}>Abrir reconhecimento</Button>
        </div>
        <div className="auth-links"><Link to="/login">Usar email ou CPF e senha</Link></div>
      </Card>
      <FacialVerificationModal
        open={open}
        title="Login facial"
        description="Centralize seu rosto. Não é necessário informar email ou CPF."
        actionLabel="Reconhecer e entrar"
        onCapture={submit}
        onClose={() => setOpen(false)}
      />
    </AuthLayout>
  );
}
