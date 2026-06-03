import { PropsWithChildren } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../lib/auth";

export function AdminProtectedRoute({ children }: PropsWithChildren) {
  const auth = useAuth();
  if (auth.status === "loading") {
    return <div className="screen-center text-muted">Verificando acesso administrativo...</div>;
  }
  if (auth.kind !== "admin") {
    return <Navigate to={auth.kind === "user" ? "/dashboard?forbidden=1" : "/login"} replace />;
  }
  return <>{children}</>;
}
