import { PropsWithChildren } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../lib/auth";

export function ProtectedRoute({ children }: PropsWithChildren) {
  const auth = useAuth();
  if (auth.status === "loading") {
    return <div className="screen-center text-muted">Verificando sessão...</div>;
  }
  if (auth.kind === "admin") {
    return <Navigate to="/admin" replace />;
  }
  if (auth.kind !== "user") {
    return <Navigate to="/login" replace />;
  }
  return <>{children}</>;
}
