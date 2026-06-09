import { PropsWithChildren } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../lib/auth";

export function FinanceProtectedRoute({ children }: PropsWithChildren) {
  const auth = useAuth();

  if (auth.status === "loading") {
    return <div className="screen-center text-muted">Verificando acesso financeiro...</div>;
  }
  if (auth.kind === "user" || auth.kind === "admin") {
    return <>{children}</>;
  }
  return <Navigate to="/login" replace />;
}
