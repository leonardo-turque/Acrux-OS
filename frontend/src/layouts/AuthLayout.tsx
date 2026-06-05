import { ReactNode } from "react";
import { BrandMark } from "../components/ui/BrandMark";

function DefaultAuthHero() {
  return (
    <>
      <BrandMark />
      <div>
        <h1>Identidade segura para a operação RoboCEP.</h1>
      </div>
      <div className="auth-hero-metrics" aria-label="Recursos do sistema">
        <div>
          <strong>Facial</strong>
          <span>Login e ponto protegidos</span>
        </div>
        <div>
          <strong>Gestão</strong>
          <span>Áreas e permissões</span>
        </div>
        <div>
          <strong>Operação</strong>
          <span>Eventos e relatórios</span>
        </div>
      </div>
    </>
  );
}

export function AuthLayout({
  children,
  hero,
  heroClassName = "",
}: {
  children: ReactNode;
  hero?: ReactNode;
  heroClassName?: string;
}) {
  return (
    <main className="auth-layout">
      <section
        className={["auth-hero", heroClassName].filter(Boolean).join(" ")}
      >
        {hero ?? <DefaultAuthHero />}
      </section>
      <section className="auth-panel-shell">{children}</section>
    </main>
  );
}
