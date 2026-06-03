import { ReactNode } from "react";

export function AuthLayout({ children }: { children: ReactNode }) {
  return <main className="auth-layout"><section className="auth-hero"><p className="eyebrow">Sirius OS</p><h1>Identidade segura para uma equipe em movimento.</h1><p>Um sistema de gestão completo para a equipe mais completa do Paraná.</p></section>{children}</main>;
}
