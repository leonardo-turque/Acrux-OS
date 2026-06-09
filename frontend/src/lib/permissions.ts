import type { User } from "./api";

export function isManager(user: User | null | undefined) {
  return Boolean(user?.permissions?.manager || user?.permissions?.area_manager || user?.areas?.some((area) => area.is_manager || area.IsManager));
}

export function isPrincipalManager(user: User | null | undefined) {
  return Boolean(user?.permissions?.manager || user?.role === "manager");
}

export function isAdminUser(user: User | null | undefined) {
  return Boolean(user?.permissions?.admin);
}

export function userAreaNames(user: User | null | undefined) {
  return (user?.areas ?? []).map((area) => area.name ?? area.slug ?? "").filter(Boolean);
}
