import { PropsWithChildren } from "react";
import { Navigate } from "react-router-dom";
import { useAuth, usePermissions } from "../lib/auth";

export function ManagerProtectedRoute({ children }: PropsWithChildren) {
  const auth = useAuth();
  const permissions = usePermissions();

  if (auth.status === "loading") {
    return <div className="screen-center text-muted">Verificando acesso de gestor...</div>;
  }
  if (auth.kind === "admin") {
    return <Navigate to="/admin" replace />;
  }
  if (auth.kind !== "user") {
    return <Navigate to="/login" replace />;
  }
  if (!permissions.isManager) {
    return <Navigate to="/dashboard?forbidden=1" replace />;
  }
  return <>{children}</>;
}
