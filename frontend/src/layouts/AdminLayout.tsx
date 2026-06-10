import { ReactNode, useEffect, useState } from "react";
import { BarChart3, CalendarDays, CircleDollarSign, ClipboardCheck, FileText, KeyRound, LayoutDashboard, LogOut, Package, Settings, SlidersHorizontal, Users } from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { FacialVerificationModal } from "../components/facial/FacialVerificationModal";
import { Alert, Button, Modal } from "../components/ui";
import { BrandMark } from "../components/ui/BrandMark";
import { getAdminFacialStatus, saveAdminFacial } from "../lib/api";
import { useAuth } from "../lib/auth";

export function AdminLayout({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const location = useLocation();
  const navigate = useNavigate();
  const [mobileOpen, setMobileOpen] = useState(false);
  const [facialPending, setFacialPending] = useState(false);
  const [facialDismissed, setFacialDismissed] = useState(false);
  const [facialSetupOpen, setFacialSetupOpen] = useState(false);
  const [facialError, setFacialError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    setFacialDismissed(false);
    getAdminFacialStatus()
      .then((status) => {
        if (active) setFacialPending(status.shouldPromptFacialSetup);
      })
      .catch((err) => {
        if (active) setFacialError(err instanceof Error ? err.message : "Falha ao consultar configuração facial.");
      });
    return () => { active = false; };
  }, [location.pathname]);

  async function logout() {
    await auth.signOut();
    navigate("/login");
  }

  const links = [
    { to: "/admin", label: "Painel", icon: LayoutDashboard },
    { to: "/admin/registrations", label: "Cadastros", icon: ClipboardCheck },
    { to: "/admin/users", label: "Usuários", icon: Users },
    { to: "/admin/calendar", label: "Calendário", icon: CalendarDays },
    { to: "/admin/events", label: "Eventos", icon: FileText },
    { to: "/admin/adjustments", label: "Ajustes", icon: SlidersHorizontal },
    { to: "/admin/reports", label: "Relatórios", icon: BarChart3 },
    { to: "/admin/financeiro", label: "Financeiro", icon: CircleDollarSign },
    { to: "/admin/produtos", label: "Produtos", icon: Package },
    { to: "/admin/access", label: "Acesso", icon: KeyRound },
    { to: "/admin/settings", label: "Meu perfil", icon: Settings },
  ];

  async function saveFacial(imageBase64: string) {
    await saveAdminFacial(imageBase64);
    setFacialPending(false);
    setFacialDismissed(false);
    setFacialError(null);
  }

  return (
    <main className="app-shell">
      <aside className={`app-sidebar ${mobileOpen ? "mobile-open" : ""}`}>
        <div>
          <div className="sidebar-brand admin-sidebar-brand">
            <p className="eyebrow">Administrador</p>
            <BrandMark />
            <h2>Centro operacional</h2>
            <p>Identidade, cadastros, acesso e serviços críticos em uma visão única.</p>
          </div>
          <nav className="nav-link-grid">
            {links.map((item) => {
              const Icon = item.icon;
              return <Link key={item.to} className={location.pathname === item.to ? "is-active" : ""} to={item.to} onClick={() => setMobileOpen(false)}><Icon size={18} aria-hidden="true" />{item.label}</Link>;
            })}
          </nav>
        </div>
        <div className="sidebar-footer">
          <div className="sidebar-profile admin-sidebar-profile">
            <strong>{auth.admin?.email ?? "Admin Acrux OS"}</strong>
            <span>Sessão administrativa</span>
          </div>
          <Button variant="ghost" onClick={logout}><LogOut size={16} aria-hidden="true" />Sair</Button>
        </div>
      </aside>
      {mobileOpen ? <button className="mobile-backdrop" aria-label="Fechar navegação" onClick={() => setMobileOpen(false)} /> : null}
      <section className="app-content">
        <header className="shell-topbar">
          <button className="mobile-menu-button" type="button" onClick={() => setMobileOpen((value) => !value)}>
            Menu
          </button>
          <div>
            <strong>{auth.admin?.email ?? "Admin Acrux OS"}</strong>
            <p className="text-muted">Sessão administrativa protegida.</p>
          </div>
        </header>
        {facialError ? <Alert tone="danger">{facialError}</Alert> : null}
        {children}
      </section>
      {facialPending && !facialDismissed && !facialSetupOpen ? (
        <Modal
          title="Configurar reconhecimento facial"
          description="Cadastre sua facial administrativa para proteger ações sensíveis e manter o acesso do painel completo."
          onClose={() => setFacialDismissed(true)}
          actions={<>
            <Button onClick={() => setFacialSetupOpen(true)}>Configurar agora</Button>
            <Button variant="outline" onClick={() => setFacialDismissed(true)}>Deixar para depois</Button>
          </>}
        >
          <Alert tone="warning">O aviso será exibido novamente no próximo acesso ao painel enquanto não houver uma facial cadastrada.</Alert>
        </Modal>
      ) : null}
      <FacialVerificationModal
        open={facialSetupOpen}
        title="Cadastrar facial administrativa"
        description="Centralize seu rosto para concluir a configuração do perfil administrativo."
        actionLabel="Cadastrar facial"
        onCapture={saveFacial}
        onClose={() => {
          setFacialSetupOpen(false);
          if (facialPending) setFacialDismissed(true);
        }}
      />
    </main>
  );
}
