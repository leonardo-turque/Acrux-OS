import { render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, expect, it, vi } from "vitest";
import { AdminPage } from "../AdminPage";

vi.mock("../../../lib/api", () => ({
  adminDashboard: vi.fn().mockResolvedValue({ pending_registrations: 1, approved_users: 2, rejected_registrations: 0, facial_active: true, backend_status: "ok", facial_status: "configured" }),
  adminLogout: vi.fn()
}));
vi.mock("../../../lib/auth", () => ({
  useAuth: () => ({ admin: { email: "admin@sirius.local" }, signOut: vi.fn() })
}));

describe("AdminPage", () => {
  it("renders dashboard title", async () => {
    render(<MemoryRouter><AdminPage /></MemoryRouter>);
    expect(await screen.findByText("Painel administrativo")).toBeInTheDocument();
  });
});
