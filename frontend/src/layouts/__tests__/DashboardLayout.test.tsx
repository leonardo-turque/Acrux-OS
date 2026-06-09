import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { DesktopDashboardLayout } from "../DashboardLayout";

const authState = {
  kind: "user",
  user: { full_name: "Membro Gestão", role: "member", areas: [{ slug: "gestao", name: "Gestão" }] },
  signOut: vi.fn(),
};
const permissionState = {
  isUser: true,
  isManager: true,
  canAccessAllAreas: true,
};

vi.mock("../../lib/auth", () => ({
  useAuth: () => authState,
  usePermissions: () => permissionState,
}));

describe("DashboardLayout", () => {
  it("shows Financeiro for an authenticated member", () => {
    permissionState.isUser = true;
    permissionState.canAccessAllAreas = false;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.getByText("Financeiro")).toBeInTheDocument();
  });

  it("hides Financeiro outside a member session", () => {
    permissionState.isUser = false;
    permissionState.canAccessAllAreas = false;
    render(<MemoryRouter><DesktopDashboardLayout><div>Conteúdo</div></DesktopDashboardLayout></MemoryRouter>);
    expect(screen.queryByText("Financeiro")).not.toBeInTheDocument();
  });
});
