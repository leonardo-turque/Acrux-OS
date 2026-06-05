import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { FaceLoginPage } from "../FaceLoginPage";

vi.mock("../../../lib/face", () => ({
  CameraError: class CameraError extends Error { code = "not_found"; },
  startCamera: vi.fn().mockRejectedValue(new Error("no camera")),
  stopCamera: vi.fn(),
  captureImageBase64: vi.fn()
}));
vi.mock("../../../lib/api", () => ({
  faceLogin: vi.fn(),
  systemStatus: vi.fn().mockResolvedValue({ backend: "ok", database: "ok", facial: { health: "ok", ready: false } })
}));
vi.mock("../../../lib/auth", () => ({
  useAuth: () => ({ refresh: vi.fn() })
}));

describe("FaceLoginPage", () => {
  it("renders the premium facial login card without legacy wording", async () => {
    render(<MemoryRouter><FaceLoginPage /></MemoryRouter>);
    expect(screen.getByText("Entrar com reconhecimento facial")).toBeInTheDocument();
    expect(screen.getByText("Reconhecimento facial seguro")).toBeInTheDocument();
    expect(screen.getByText("Usar usuário institucional e senha")).toBeInTheDocument();
    expect(await screen.findByText("Aguardando serviço facial")).toBeInTheDocument();
    expect(screen.queryByText(/entrar sem informar/i)).not.toBeInTheDocument();
    expect(screen.queryByText(/email ou cpf/i)).not.toBeInTheDocument();
  });
});
