import { ScanFace, ShieldCheck, Video } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Alert, Badge, Button, Modal, Spinner } from "../ui";
import { CameraError, captureImageBase64, startCamera, stopCamera } from "../../lib/face";
import { messages } from "../../lib/copy";

type FacialState =
  | "initializing"
  | "permission_pending"
  | "camera_ready"
  | "capturing"
  | "verifying"
  | "success"
  | "identity_not_confirmed"
  | "permission_blocked"
  | "camera_unavailable"
  | "service_unavailable"
  | "error";

type StatusTone = "neutral" | "success" | "warning" | "danger" | "info";

type FacialStatusCopy = {
  badgeTone: StatusTone;
  badgeText: string;
  title: string;
  description: string;
};

const facialStateCopy: Record<FacialState, FacialStatusCopy> = {
  initializing: {
    badgeTone: "info",
    badgeText: "Inicializando",
    title: "Iniciando câmera com segurança...",
    description: "Estamos preparando a validação facial para esta sessão.",
  },
  permission_pending: {
    badgeTone: "warning",
    badgeText: "Aguardando permissão",
    title: "Permita o uso da câmera no navegador para continuar.",
    description: "Estamos aguardando a liberação da câmera para iniciar o reconhecimento facial.",
  },
  camera_ready: {
    badgeTone: "success",
    badgeText: "Câmera ativa",
    title: messages.cameraCenterFace,
    description: "Mantenha o rosto visível, com boa iluminação e alinhado ao guia da tela.",
  },
  capturing: {
    badgeTone: "info",
    badgeText: "Capturando",
    title: "Capturando imagem facial...",
    description: "Mantenha o rosto estável por alguns instantes para concluir a captura.",
  },
  verifying: {
    badgeTone: "info",
    badgeText: "Validando",
    title: messages.faceVerifying,
    description: "Seu acesso está sendo validado pelo serviço facial do Acrux OS.",
  },
  success: {
    badgeTone: "success",
    badgeText: "Confirmado",
    title: messages.faceConfirmed,
    description: "Redirecionando para o ambiente autenticado.",
  },
  identity_not_confirmed: {
    badgeTone: "warning",
    badgeText: "Nova tentativa",
    title: "Reconhecimento não confirmado",
    description: messages.faceRejected,
  },
  permission_blocked: {
    badgeTone: "warning",
    badgeText: "Permissão bloqueada",
    title: "A câmera ainda não foi liberada.",
    description: "Verifique a permissão do navegador e tente novamente quando a câmera estiver disponível.",
  },
  camera_unavailable: {
    badgeTone: "warning",
    badgeText: "Sem câmera",
    title: "Nenhuma câmera compatível foi localizada.",
    description: "Use o login institucional ou conecte uma câmera e tente novamente.",
  },
  service_unavailable: {
    badgeTone: "warning",
    badgeText: "Serviço indisponível",
    title: "O reconhecimento facial está temporariamente indisponível.",
    description: "Tente novamente em instantes ou use o login institucional para continuar.",
  },
  error: {
    badgeTone: "warning",
    badgeText: "Aguardando câmera",
    title: "Estamos aguardando a liberação da câmera.",
    description: "Revise as permissões do navegador e tente novamente quando a câmera estiver pronta.",
  },
};

function normalizeText(value: string) {
  return value
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase();
}

function mapCameraError(error: unknown): { state: FacialState; hint: string } {
  if (error instanceof CameraError) {
    if (error.code === "permission_denied") {
      return {
        state: "permission_blocked",
        hint: "Verifique a permissão de câmera no navegador e tente novamente.",
      };
    }
    if (error.code === "not_found" || error.code === "unsupported") {
      return {
        state: "camera_unavailable",
        hint: "Use o login institucional ou habilite uma câmera compatível neste dispositivo.",
      };
    }
  }

  return {
    state: "error",
    hint: "Estamos aguardando a liberação da câmera. Verifique a permissão no navegador e tente novamente.",
  };
}

function mapVerificationError(error: unknown): { state: FacialState; hint: string } {
  const message = error instanceof Error ? error.message : "";
  const normalized = normalizeText(message);

  if (
    normalized.includes("camera ainda esta iniciando")
    || normalized.includes("captura da imagem ainda nao esta disponivel")
  ) {
    return {
      state: "permission_pending",
      hint: "A câmera ainda está iniciando. Aguarde alguns instantes e tente novamente.",
    };
  }

  if (
    normalized.includes("temporariamente indisponivel")
    || normalized.includes("servico facial")
    || normalized.includes("reconhecimento facial")
    || normalized.includes("carreg")
    || normalized.includes("iniciando")
  ) {
    return {
      state: "service_unavailable",
      hint: "Tente novamente em instantes ou use o login institucional para continuar.",
    };
  }

  if (
    normalized.includes("confirmar")
    || normalized.includes("identidade")
    || normalized.includes("rosto")
    || normalized.includes("face")
    || normalized.includes("captura")
    || normalized.includes("camera")
  ) {
    return {
      state: "identity_not_confirmed",
      hint: "Ajuste a iluminação, centralize o rosto e tente novamente.",
    };
  }

  return {
    state: "identity_not_confirmed",
    hint: "Ajuste a iluminação, centralize o rosto e tente novamente.",
  };
}

export function FacialVerificationModal({
  open,
  title = "Reconhecimento facial",
  description = "Use um ambiente iluminado e mantenha seu rosto centralizado.",
  actionLabel = "Verificar identidade",
  alternativeActionLabel,
  onCapture,
  onClose,
  onAlternativeAction,
}: {
  open: boolean;
  title?: string;
  description?: string;
  actionLabel?: string;
  alternativeActionLabel?: string;
  onCapture: (imageBase64: string) => Promise<void>;
  onClose: () => void;
  onAlternativeAction?: () => void;
}) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const sessionRef = useRef(0);
  const permissionHintTimeoutRef = useRef<number | null>(null);
  const successTimeoutRef = useRef<number | null>(null);
  const [state, setState] = useState<FacialState>("initializing");
  const [contextMessage, setContextMessage] = useState<string | null>(null);

  function clearTimers() {
    if (permissionHintTimeoutRef.current !== null) {
      window.clearTimeout(permissionHintTimeoutRef.current);
      permissionHintTimeoutRef.current = null;
    }
    if (successTimeoutRef.current !== null) {
      window.clearTimeout(successTimeoutRef.current);
      successTimeoutRef.current = null;
    }
  }

  function releaseCamera() {
    stopCamera(streamRef.current);
    streamRef.current = null;
    if (videoRef.current) videoRef.current.srcObject = null;
  }

  function schedulePermissionHint(sessionId: number) {
    permissionHintTimeoutRef.current = window.setTimeout(() => {
      if (sessionRef.current !== sessionId || streamRef.current?.active) return;
      setState("permission_pending");
      setContextMessage("Estamos aguardando a liberação da câmera.");
    }, 1400);
  }

  async function beginCameraFlow(sessionId: number) {
    if (!videoRef.current) return;

    clearTimers();
    releaseCamera();
    setContextMessage(null);
    setState("initializing");
    schedulePermissionHint(sessionId);

    try {
      const stream = await startCamera(videoRef.current);
      if (sessionRef.current !== sessionId) {
        stopCamera(stream);
        return;
      }
      clearTimers();
      streamRef.current = stream;
      setContextMessage(null);
      setState("camera_ready");
    } catch (error) {
      if (sessionRef.current !== sessionId) return;
      clearTimers();
      const failure = mapCameraError(error);
      setContextMessage(failure.hint);
      setState(failure.state);
    }
  }

  useEffect(() => {
    if (!open) return undefined;

    const sessionId = sessionRef.current + 1;
    sessionRef.current = sessionId;
    void beginCameraFlow(sessionId);

    return () => {
      sessionRef.current += 1;
      clearTimers();
      releaseCamera();
      setContextMessage(null);
    };
  }, [open]);

  if (!open) return null;

  async function submit() {
    if (!videoRef.current || !streamRef.current?.active) {
      setState("permission_pending");
      setContextMessage("A câmera ainda está iniciando. Permita o uso da câmera no navegador para continuar.");
      return;
    }

    const sessionId = sessionRef.current;
    setContextMessage(null);
    setState("capturing");

    try {
      const image = captureImageBase64(videoRef.current);
      if (sessionRef.current !== sessionId) return;
      setState("verifying");
      await onCapture(image);
      if (sessionRef.current !== sessionId) return;
      setState("success");
      successTimeoutRef.current = window.setTimeout(() => {
        if (sessionRef.current !== sessionId) return;
        close();
      }, 650);
    } catch (error) {
      if (sessionRef.current !== sessionId) return;
      const failure = mapVerificationError(error);
      setContextMessage(failure.hint);
      setState(failure.state);
    }
  }

  async function retryCamera() {
    const sessionId = sessionRef.current + 1;
    sessionRef.current = sessionId;
    await beginCameraFlow(sessionId);
  }

  function close() {
    sessionRef.current += 1;
    clearTimers();
    releaseCamera();
    setContextMessage(null);
    onClose();
  }

  function useInstitutionalLogin() {
    close();
    onAlternativeAction?.();
  }

  const statusCopy = facialStateCopy[state];
  const showRetry = state === "permission_pending" || state === "permission_blocked" || state === "camera_unavailable" || state === "service_unavailable" || state === "identity_not_confirmed" || state === "error";
  const busy = state === "capturing" || state === "verifying";
  const canSubmit = Boolean(streamRef.current?.active) && state === "camera_ready";
  const showOverlay = state !== "camera_ready";
  const overlayBusy = state === "initializing" || state === "capturing" || state === "verifying";
  const contextTone = state === "camera_ready" ? "info" : "warning";

  return (
    <Modal title={title} description={description} onClose={close} size="lg">
      <div className="facial-modal-grid">
        <div className={`facial-camera-stage facial-stage-${state}`}>
          <div className="facial-video-shell">
            <video ref={videoRef} className="facial-video" muted playsInline autoPlay />
            <div className="facial-target" aria-hidden="true">
              <div className="facial-target-ring" />
            </div>
            {showOverlay ? (
              <div className="facial-camera-overlay" aria-live="polite">
                <div className="facial-camera-overlay-card">
                  {overlayBusy ? <Spinner size="lg" /> : <Video size={24} aria-hidden="true" />}
                  <strong>{statusCopy.title}</strong>
                  <p>{statusCopy.description}</p>
                </div>
              </div>
            ) : null}
          </div>
          <div className="facial-camera-footer">
            <span className="facial-camera-pulse" aria-hidden="true" />
            <span>Preview protegido para validação facial</span>
          </div>
        </div>

        <div className="facial-side-panel">
          <div className="facial-status-card">
            <div className="facial-status-card-head">
              <Badge tone={statusCopy.badgeTone}>{statusCopy.badgeText}</Badge>
              <ScanFace size={18} aria-hidden="true" />
            </div>
            <strong>{statusCopy.title}</strong>
            <p>{statusCopy.description}</p>
          </div>

          {contextMessage ? (
            <Alert tone={contextTone}>{contextMessage}</Alert>
          ) : (
            <Alert tone="info">Mantenha o rosto centralizado, retire obstáculos do enquadramento e use um ambiente bem iluminado.</Alert>
          )}

          <div className="facial-guidance-list" aria-label="Orientações de uso">
            <div>
              <ShieldCheck size={16} aria-hidden="true" />
              <span>A validação confirma apenas usuários aprovados e ativos.</span>
            </div>
            <div>
              <ScanFace size={16} aria-hidden="true" />
              <span>Use a câmera frontal e mantenha o rosto dentro da área indicada.</span>
            </div>
          </div>

          <div className="facial-actions">
            <Button className="facial-primary-action" size="lg" onClick={submit} loading={busy} disabled={!canSubmit}>
              {actionLabel}
            </Button>
            {showRetry ? (
              <Button variant="outline" onClick={retryCamera}>
                Tentar novamente
              </Button>
            ) : null}
            {alternativeActionLabel && onAlternativeAction ? (
              <Button className="facial-alternative-action" variant="ghost" onClick={useInstitutionalLogin}>
                {alternativeActionLabel}
              </Button>
            ) : null}
            <Button variant="outline" onClick={close}>
              Cancelar
            </Button>
          </div>
        </div>
      </div>
    </Modal>
  );
}
