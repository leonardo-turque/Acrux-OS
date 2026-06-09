import type { User } from "./api";

function normalizeArea(value: string | null | undefined) {
  return String(value ?? "").trim().normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
}

export function isManagementAreaMember(user: User | null | undefined) {
  const legacyArea = normalizeArea(user?.area);
  return Boolean(
    legacyArea === "gestao" || legacyArea.startsWith("gestao") ||
    user?.areas?.some((area) => {
      const slug = normalizeArea(area.slug);
      const name = normalizeArea(area.name);
      return slug === "gestao" || name === "gestao" || name.startsWith("gestao");
    }),
  );
}

export function isManager(user: User | null | undefined) {
  return Boolean(isManagementAreaMember(user) || user?.permissions?.area_manager || user?.areas?.some((area) => area.is_manager || area.IsManager));
}

export function canAccessAllAreas(user: User | null | undefined) {
  return isManagementAreaMember(user);
}

export function isAdminUser(user: User | null | undefined) {
  return Boolean(user?.permissions?.admin);
}

export function userAreaNames(user: User | null | undefined) {
  return (user?.areas ?? []).map((area) => area.name ?? area.slug ?? "").filter(Boolean);
}
