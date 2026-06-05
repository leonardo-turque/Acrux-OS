import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { getAdminFacialStatus } from "../../../lib/api";
import { AdminPage } from "../AdminPage";

vi.mock("../../../lib/api", () => ({
  adminDashboard: vi.fn().mockResolvedValue({ pending_registrations: 1, approved_users: 2, rejected_registrations: 0, facial_active: true, backend_status: "ok", facial_status: "configured" }),
  adminLogout: vi.fn(),
  getAdminFacialStatus: vi.fn().mockResolvedValue({ userId: "admin@robocep.com.br", isAdmin: true, hasFacial: true, shouldPromptFacialSetup: false }),
  listRegistrations: vi.fn().mockResolvedValue({ items: [] }),
  systemStatus: vi.fn().mockResolvedValue({ backend: "ok", database: "ok", facial: { health: "ok", ready: true } }),
  saveAdminFacial: vi.fn()
}));
vi.mock("../../../lib/auth", () => ({
  useAuth: () => ({ admin: { email: "admin@robocep.com.br" }, signOut: vi.fn() })
}));

describe("AdminPage", () => {
  it("renders dashboard title", async () => {
    render(<MemoryRouter><AdminPage /></MemoryRouter>);
    expect(await screen.findByText("Painel administrativo")).toBeInTheDocument();
  });

  it("shows the pending facial prompt again on a later dashboard access", async () => {
    vi.mocked(getAdminFacialStatus).mockResolvedValue({ userId: "admin@robocep.com.br", isAdmin: true, hasFacial: false, shouldPromptFacialSetup: true });
    const firstAccess = render(<MemoryRouter><AdminPage /></MemoryRouter>);
    expect(await screen.findByText("Configurar reconhecimento facial")).toBeInTheDocument();
    await userEvent.click(screen.getByText("Deixar para depois"));
    expect(screen.queryByText("Configurar reconhecimento facial")).not.toBeInTheDocument();
    firstAccess.unmount();

    render(<MemoryRouter><AdminPage /></MemoryRouter>);
    expect(await screen.findByText("Configurar reconhecimento facial")).toBeInTheDocument();
    vi.mocked(getAdminFacialStatus).mockResolvedValue({ userId: "admin@robocep.com.br", isAdmin: true, hasFacial: true, shouldPromptFacialSetup: false });
  });
});
