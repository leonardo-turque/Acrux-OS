export type CameraErrorCode = "unsupported" | "permission_denied" | "not_found" | "unknown";

export class CameraError extends Error {
  code: CameraErrorCode;

  constructor(code: CameraErrorCode, message: string) {
    super(message);
    this.name = "CameraError";
    this.code = code;
  }
}

export function cameraIsSupported() {
  return Boolean(navigator.mediaDevices && navigator.mediaDevices.getUserMedia);
}

export async function startCamera(video: HTMLVideoElement, existingStream?: MediaStream | null): Promise<MediaStream> {
  if (existingStream && existingStream.active) {
    video.srcObject = existingStream;
    await video.play();
    return existingStream;
  }

  if (!cameraIsSupported()) {
    throw new CameraError("unsupported", "Seu navegador não suporta acesso à câmera.");
  }

  try {
    const stream = await navigator.mediaDevices.getUserMedia({
      video: {
        facingMode: "user",
        width: { ideal: 640 },
        height: { ideal: 480 }
      },
      audio: false
    });

    video.srcObject = stream;
    await video.play();
    return stream;
  } catch (err) {
    if (err instanceof DOMException) {
      if (err.name === "NotAllowedError" || err.name === "SecurityError") {
        throw new CameraError("permission_denied", "Permissão da câmera negada. Libere o acesso à câmera no navegador.");
      }
      if (err.name === "NotFoundError" || err.name === "OverconstrainedError") {
        throw new CameraError("not_found", "Nenhuma câmera foi encontrada.");
      }
    }
    throw new CameraError("unknown", "Não foi possível acessar a câmera.");
  }
}

export function stopCamera(stream?: MediaStream | null) {
  stream?.getTracks().forEach((track) => track.stop());
}

export function captureImageBase64(video: HTMLVideoElement): string {
  if (!video.videoWidth || !video.videoHeight) {
    throw new Error("A câmera ainda não está pronta para captura.");
  }
  const canvas = document.createElement("canvas");
  canvas.width = video.videoWidth;
  canvas.height = video.videoHeight;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw new Error("Não foi possível acessar o contexto da câmera.");
  }

  ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
  return canvas.toDataURL("image/jpeg", 0.9);
}
