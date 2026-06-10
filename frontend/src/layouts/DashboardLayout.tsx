import { ReactNode, useEffect, useMemo, useState } from "react";
import { CalendarDays, CircleDollarSign, Clock3, LayoutDashboard, LogOut, Package, Settings, FileText, SlidersHorizontal } from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Badge, Button } from "../components/ui";
import { BrandMark } from "../components/ui/BrandMark";
import { areaLabel } from "../lib/areas";
import { useAuth, usePermissions } from "../lib/auth";
import { userAreaNames } from "../lib/permissions";
import { roleLabel } from "../lib/status";

type NavItem = { to: string; label: string; icon: typeof LayoutDashboard };

function useMobileLayout() {
  const [mobile, setMobile] = useState(false);
  useEffect(() => {
    const query = window.matchMedia("(max-width: 860px)");
    const update = () => setMobile(query.matches);
    update();
    query.addEventListener("change", update);
    return () => query.removeEventListener("change", update);
  }, []);
  return mobile;
}

function useDashboardShellData() {
  const auth = useAuth();
  const permissions = usePermissions();
  const navigate = useNavigate();
  const location = useLocation();
  const areas = useMemo(() => userAreaNames(auth.user).map(areaLabel), [auth.user]);
  const links: NavItem[] = [
    { to: "/dashboard", label: "Painel", icon: LayoutDashboard },
    { to: "/calendar", label: "Calendário", icon: CalendarDays },
    { to: "/attendance", label: "Ponto", icon: Clock3 },
    { to: "/settings", label: "Configurações", icon: Settings },
  ];
  const managerLinks: NavItem[] = permissions.isManager ? [
    { to: "/manager/events", label: "Eventos", icon: CalendarDays },
    { to: "/manager/adjustments", label: "Ajustes", icon: SlidersHorizontal },
    { to: "/manager/reports", label: "Relatórios", icon: FileText },
  ] : [];
  const financeLinks: NavItem[] = permissions.isUser ? [
    { to: "/financeiro", label: "Financeiro", icon: CircleDollarSign },
    { to: "/produtos", label: "Produtos", icon: Package },
  ] : [];

  async function signOut() {
    await auth.signOut();
    navigate("/login");
  }

  return { auth, permissions, location, areas, links, managerLinks, financeLinks, signOut };
}

function NavLinks({ items, activePath, onNavigate }: { items: NavItem[]; activePath: string; onNavigate?: () => void }) {
  return (
    <>
      {items.map((item) => {
        const Icon = item.icon;
        return (
          <Link key={item.to} className={activePath === item.to ? "is-active" : ""} to={item.to} onClick={onNavigate}>
            <Icon size={18} aria-hidden="true" />
            {item.label}
          </Link>
        );
      })}
    </>
  );
}

export function DesktopDashboardLayout({ children }: { children: ReactNode }) {
  const { auth, permissions, location, areas, links, managerLinks, financeLinks, signOut } = useDashboardShellData();
  return (
    <main className="desktop-shell">
      <aside className="desktop-sidebar">
        <div>
          <div className="sidebar-brand">
            <BrandMark />
            <h2>Minha operação</h2>
            <p>Presença, eventos, áreas e dados de conta em uma rotina clara.</p>
          </div>
          <div className="sidebar-profile">
            <strong>{auth.user?.full_name ?? "Conta Acrux"}</strong>
            <span>{roleLabel(permissions.isManager ? "manager" : "member")}</span>
          </div>
          <nav className="nav-link-grid" aria-label="Navegação principal">
            <NavLinks items={links} activePath={location.pathname} />
            {managerLinks.length ? <div className="nav-separator">Gestão</div> : null}
            <NavLinks items={managerLinks} activePath={location.pathname} />
            {financeLinks.length ? <div className="nav-separator">Equipe</div> : null}
            <NavLinks items={financeLinks} activePath={location.pathname} />
          </nav>
        </div>
        <div className="sidebar-footer">
          <div className="sidebar-badges">
            {areas.slice(0, 3).map((area) => <Badge key={area}>{area}</Badge>)}
          </div>
          <Button variant="ghost" onClick={signOut}><LogOut size={16} aria-hidden="true" />Sair</Button>
        </div>
      </aside>
      <section className="desktop-content">{children}</section>
    </main>
  );
}

export function MobileDashboardLayout({ children }: { children: ReactNode }) {
  const { auth, permissions, location, areas, links, managerLinks, financeLinks, signOut } = useDashboardShellData();
  const [open, setOpen] = useState(false);
  return (
    <main className="mobile-shell">
      <header className="mobile-topbar">
        <button className="mobile-menu-button" type="button" onClick={() => setOpen(true)}>Menu</button>
        <div>
          <strong>{auth.user?.full_name ?? "Conta Acrux"}</strong>
          <p>{roleLabel(permissions.isManager ? "manager" : "member")}{areas[0] ? ` • ${areas[0]}` : ""}</p>
        </div>
      </header>
      {open ? (
        <>
          <button className="mobile-backdrop" aria-label="Fechar navegação" onClick={() => setOpen(false)} />
          <aside className="mobile-drawer">
            <div>
              <BrandMark />
              <h2>Menu</h2>
              <nav className="nav-link-grid" aria-label="Navegação mobile">
                <NavLinks items={links} activePath={location.pathname} onNavigate={() => setOpen(false)} />
                {managerLinks.length ? <div className="nav-separator">Gestão</div> : null}
                <NavLinks items={managerLinks} activePath={location.pathname} onNavigate={() => setOpen(false)} />
                {financeLinks.length ? <div className="nav-separator">Equipe</div> : null}
                <NavLinks items={financeLinks} activePath={location.pathname} onNavigate={() => setOpen(false)} />
              </nav>
            </div>
            <Button variant="ghost" onClick={signOut}><LogOut size={16} aria-hidden="true" />Sair</Button>
          </aside>
        </>
      ) : null}
      <section className="mobile-content">{children}</section>
    </main>
  );
}

export function DashboardLayout({ children }: { children: ReactNode }) {
  return useMobileLayout() ? <MobileDashboardLayout>{children}</MobileDashboardLayout> : <DesktopDashboardLayout>{children}</DesktopDashboardLayout>;
}
