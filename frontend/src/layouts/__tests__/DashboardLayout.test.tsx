import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { DesktopDashboardLayout } from "../DashboardLayout";

const authState = {
  user: { full_name: "Gestor Principal", role: "manager", areas: [{ name: "Projetos" }] },
  signOut: vi.fn(),
};
const permissionState = {
  isManager: true,
  isPrincipalManager: true,
};

vi.mock("../../lib/auth", () => ({
  useAuth: () => authState,
  usePermissions: () => permissionState,
}));

describe("DashboardLayout", () => {
  it("shows Financeiro for a principal manager", () => {
    permissionState.isPrincipalManager = true;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.getByText("Financeiro")).toBeInTheDocument();
  });

  it("hides Financeiro for an area-only manager", () => {
    permissionState.isPrincipalManager = false;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.queryByText("Financeiro")).not.toBeInTheDocument();
  });
});
