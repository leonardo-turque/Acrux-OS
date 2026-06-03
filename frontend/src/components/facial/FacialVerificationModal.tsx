import { useEffect, useRef, useState } from "react";
import { Button, Modal } from "../ui";
import { CameraError, captureImageBase64, startCamera, stopCamera } from "../../lib/face";
import { messages } from "../../lib/copy";

export type FacialState =
  | "idle"
  | "requesting_camera"
  | "camera_ready"
  | "validating_camera"
  | "capturing"
  | "verifying"
  | "success"
  | "error"
  | "permission_denied"
  | "no_camera"
  | "service_loading";

const stateText: Record<FacialState, string> = {
  idle: messages.cameraPreparing,
  requesting_camera: messages.cameraPreparing,
  camera_ready: messages.cameraCenterFace,
  validating_camera: "Validando a câmera...",
  capturing: "Capturando imagem...",
  verifying: messages.faceVerifying,
  success: messages.faceConfirmed,
  error: messages.faceRejected,
  permission_denied: "Aguardando câmera...",
  no_camera: "Aguardando câmera...",
  service_loading: messages.facialLoading,
};

export function FacialVerificationModal({
  open,
  title = "Reconhecimento facial",
  description = "Use um ambiente iluminado e mantenha seu rosto centralizado.",
  actionLabel = "Verificar identidade",
  onCapture,
  onClose,
}: {
  open: boolean;
  title?: string;
  description?: string;
  actionLabel?: string;
  onCapture: (imageBase64: string) => Promise<void>;
  onClose: () => void;
}) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const [state, setState] = useState<FacialState>("idle");

  useEffect(() => {
    if (!open) return undefined;
    let canceled = false;

    async function start() {
      if (!videoRef.current || streamRef.current?.active) return;
      setState("requesting_camera");
      try {
        streamRef.current = await startCamera(videoRef.current);
        if (!canceled) setState("camera_ready");
      } catch (err) {
        console.warn("Falha ao iniciar câmera", err);
        if (err instanceof CameraError && err.code === "permission_denied") {
          setState("permission_denied");
        } else if (err instanceof CameraError && err.code === "not_found") {
          setState("no_camera");
        } else {
          setState("requesting_camera");
        }
      }
    }

    start();
    const interval = window.setInterval(() => {
      if (!streamRef.current?.active) return;
      setState((current) => current === "camera_ready" ? "validating_camera" : current);
      window.setTimeout(() => setState((current) => current === "validating_camera" ? "camera_ready" : current), 220);
    }, 2000);

    return () => {
      canceled = true;
      window.clearInterval(interval);
      stopCamera(streamRef.current);
      streamRef.current = null;
    };
  }, [open]);

  if (!open) return null;

  async function submit() {
    if (!videoRef.current || !streamRef.current?.active) {
      setState("requesting_camera");
      return;
    }
    setState("capturing");
    try {
      const image = captureImageBase64(videoRef.current);
      setState("verifying");
      await onCapture(image);
      setState("success");
      window.setTimeout(onClose, 550);
    } catch (err) {
      const message = err instanceof Error ? err.message : messages.faceRejected;
      setState(message.toLowerCase().includes("carreg") || message.toLowerCase().includes("iniciando") ? "service_loading" : "error");
    }
  }

  function close() {
    stopCamera(streamRef.current);
    streamRef.current = null;
    onClose();
  }

  const busy = state === "requesting_camera" || state === "capturing" || state === "verifying";
  const canSubmit = streamRef.current?.active && !busy;

  return (
    <Modal title={title} description={description} onClose={close}>
      <div className="facial-frame">
        <div className="facial-video-shell">
          <video ref={videoRef} className="facial-video" muted playsInline autoPlay />
        </div>
        <div className="facial-status">
          <strong>{stateText[state]}</strong>
        </div>
        <div className="facial-actions">
          <Button onClick={submit} loading={busy} disabled={!canSubmit}>{actionLabel}</Button>
          <Button variant="outline" onClick={close}>Cancelar</Button>
        </div>
      </div>
    </Modal>
  );
}
