import { createContext, PropsWithChildren, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { adminLogout, adminSession, authSession, logout, type AdminSessionResponse, type User } from "./api";
import { canAccessAllAreas, isManagementAreaMember, isManager } from "./permissions";

type AuthKind = "anonymous" | "user" | "admin";
type AuthStatus = "loading" | "ready";

type AuthContextValue = {
  kind: AuthKind;
  status: AuthStatus;
  user: User | null;
  admin: AdminSessionResponse["admin"] | null;
  refresh: () => Promise<void>;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: PropsWithChildren) {
  const [kind, setKind] = useState<AuthKind>("anonymous");
  const [status, setStatus] = useState<AuthStatus>("loading");
  const [user, setUser] = useState<User | null>(null);
  const [admin, setAdmin] = useState<AdminSessionResponse["admin"] | null>(null);

  const refresh = useCallback(async () => {
    setStatus("loading");
    try {
      try {
        const session = await authSession();
        setKind("user");
        setUser(session.user);
        setAdmin(null);
        return;
      } catch {
        // fallback para sessão admin
      }

      try {
        const session = await adminSession();
        setKind("admin");
        setAdmin(session.admin);
        setUser(null);
        return;
      } catch {
        setKind("anonymous");
        setUser(null);
        setAdmin(null);
      }
    } finally {
      setStatus("ready");
    }
  }, []);

  useEffect(() => {
    refresh().finally(() => setStatus("ready"));
  }, [refresh]);

  const signOut = useCallback(async () => {
    if (kind === "admin") {
      await adminLogout().catch(() => undefined);
    }
    if (kind === "user") {
      await logout().catch(() => undefined);
    }
    setKind("anonymous");
    setUser(null);
    setAdmin(null);
    setStatus("ready");
  }, [kind]);

  const value = useMemo<AuthContextValue>(() => ({
    kind,
    status,
    user,
    admin,
    refresh,
    signOut,
  }), [admin, kind, refresh, signOut, status, user]);

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth deve ser usado dentro de AuthProvider");
  }
  return ctx;
}

export function usePermissions() {
  const auth = useAuth();
  return {
    isAuthenticated: auth.kind !== "anonymous",
    isUser: auth.kind === "user",
    isAdmin: auth.kind === "admin",
    isManager: auth.kind === "user" && isManager(auth.user),
    isManagementAreaMember: auth.kind === "user" && isManagementAreaMember(auth.user),
    canAccessAllAreas: auth.kind === "admin" || (auth.kind === "user" && canAccessAllAreas(auth.user)),
  };
}
