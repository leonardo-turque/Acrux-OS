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
  it("does not ask for email or CPF", () => {
    render(<MemoryRouter><FaceLoginPage /></MemoryRouter>);
    expect(screen.queryByText("Email ou CPF")).not.toBeInTheDocument();
  });
});
