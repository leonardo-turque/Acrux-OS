import { PropsWithChildren } from "react";
import { Navigate } from "react-router-dom";
import { useAuth, usePermissions } from "../lib/auth";

export function FinanceProtectedRoute({ children }: PropsWithChildren) {
  const auth = useAuth();
  const permissions = usePermissions();

  if (auth.status === "loading") {
    return <div className="screen-center text-muted">Verificando acesso financeiro...</div>;
  }
  if (auth.kind === "admin" || permissions.isPrincipalManager) {
    return <>{children}</>;
  }
  return <Navigate to={auth.kind === "user" ? "/dashboard?forbidden=1" : "/login"} replace />;
}
