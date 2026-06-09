import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { DesktopDashboardLayout } from "../DashboardLayout";

const authState = {
  user: { full_name: "Membro Gestão", role: "member", areas: [{ slug: "gestao", name: "Gestão" }] },
  signOut: vi.fn(),
};
const permissionState = {
  isManager: true,
  canAccessAllAreas: true,
};

vi.mock("../../lib/auth", () => ({
  useAuth: () => authState,
  usePermissions: () => permissionState,
}));

describe("DashboardLayout", () => {
  it("shows Financeiro for a management area member", () => {
    permissionState.canAccessAllAreas = true;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.getByText("Financeiro")).toBeInTheDocument();
  });

  it("hides Financeiro for an area-only manager outside management", () => {
    permissionState.canAccessAllAreas = false;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.queryByText("Financeiro")).not.toBeInTheDocument();
  });
});
