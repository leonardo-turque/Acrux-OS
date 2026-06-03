import { ReactNode, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Button } from "../components/ui";
import { useAuth } from "../lib/auth";

export function AdminLayout({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const location = useLocation();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);

  async function logout() {
    await auth.signOut();
    navigate("/login");
  }

  const links = [
    { to: "/admin", label: "Painel" },
    { to: "/admin/registrations", label: "Cadastros" },
    { to: "/admin/users", label: "Usuários" },
    { to: "/admin/calendar", label: "Calendário" },
    { to: "/admin/events", label: "Eventos" },
    { to: "/admin/adjustments", label: "Ajustes" },
    { to: "/admin/reports", label: "Relatórios" },
    { to: "/admin/access", label: "Acesso" },
  ];

  return (
    <main className="app-shell">
      <aside className={`app-sidebar ${mobileOpen ? "mobile-open" : ""}`}>
        <div>
          <p className="eyebrow">Administrador</p>
          <h2>Sirius OS</h2>
          <p>Controle integral de identidade, cadastros e operação.</p>
          <nav className="nav-link-grid">
            {links.map((item) => <Link key={item.to} className={location.pathname === item.to ? "is-active" : ""} to={item.to} onClick={() => setMobileOpen(false)}>{item.label}</Link>)}
          </nav>
        </div>
        <Button variant="ghost" onClick={logout}>Sair</Button>
      </aside>
      {mobileOpen ? <button className="mobile-backdrop" aria-label="Fechar navegação" onClick={() => setMobileOpen(false)} /> : null}
      <section className="app-content">
        <header className="shell-topbar">
          <button className="mobile-menu-button" type="button" onClick={() => setMobileOpen((value) => !value)}>
            Menu
          </button>
          <div>
            <strong>{auth.admin?.email ?? "Admin Sirius OS"}</strong>
            <p className="text-muted">Sessão administrativa protegida.</p>
          </div>
        </header>
        {children}
      </section>
    </main>
  );
}
