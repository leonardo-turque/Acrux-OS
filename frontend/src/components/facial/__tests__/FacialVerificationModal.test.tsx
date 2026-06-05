import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { FacialVerificationModal } from "../FacialVerificationModal";

const faceMocks = vi.hoisted(() => ({
  captureImageBase64: vi.fn(),
  startCamera: vi.fn(),
  stopCamera: vi.fn(),
}));

vi.mock("../../../lib/face", () => ({
  CameraError: class CameraError extends Error {
    code: string;

    constructor(code: string, message: string) {
      super(message);
      this.code = code;
    }
  },
  captureImageBase64: faceMocks.captureImageBase64,
  startCamera: faceMocks.startCamera,
  stopCamera: faceMocks.stopCamera,
}));

describe("FacialVerificationModal", () => {
  it("shows a soft permission message without rendering blocked camera wording", async () => {
    faceMocks.startCamera.mockRejectedValueOnce(new Error("camera blocked"));

    render(
      <FacialVerificationModal
        open
        onCapture={vi.fn()}
        onClose={vi.fn()}
        onAlternativeAction={vi.fn()}
        alternativeActionLabel="Usar login institucional"
      />,
    );

    await waitFor(() => {
      expect(screen.getAllByText("Estamos aguardando a liberação da câmera.").length).toBeGreaterThan(0);
    });

    expect(screen.getByText(/verifique a permissão no navegador e tente novamente/i)).toBeInTheDocument();
    expect(screen.queryByText(/não foi possível.*câmera/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/erro ao acessar.*câmera/i)).not.toBeInTheDocument();
  });

  it("uses the fallback login action and closes the stream safely", async () => {
    const onAlternativeAction = vi.fn();
    const onClose = vi.fn();
    faceMocks.startCamera.mockRejectedValueOnce(new Error("camera blocked"));

    const view = render(
      <FacialVerificationModal
        open
        onCapture={vi.fn()}
        onClose={onClose}
        onAlternativeAction={onAlternativeAction}
        alternativeActionLabel="Usar login institucional"
      />,
    );

    const button = view.container.querySelector<HTMLButtonElement>(".facial-alternative-action");
    expect(button).not.toBeNull();
    await userEvent.click(button!);

    expect(onAlternativeAction).toHaveBeenCalledTimes(1);
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(faceMocks.stopCamera).toHaveBeenCalled();
  });
});
