import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { LoginPage } from "../LoginPage";

vi.mock("../../../lib/api", () => ({ login: vi.fn() }));
vi.mock("../../../lib/auth", () => ({
  useAuth: () => ({ refresh: vi.fn() })
}));

describe("LoginPage", () => {
  it("renders password login and facial login link", () => {
    render(<MemoryRouter><LoginPage /></MemoryRouter>);
    expect(screen.getByText("Entrar no Acrux OS")).toBeInTheDocument();
    expect(screen.getByText("@robocep.com.br")).toBeInTheDocument();
    expect(screen.getByText("Entrar com reconhecimento facial")).toBeInTheDocument();
  });
});
