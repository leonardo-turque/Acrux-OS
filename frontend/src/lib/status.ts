export const statusLabels: Record<string, string> = {
  pending_email_verification: "Aguardando confirmação de email",
  pending_admin_approval: "Aguardando aprovação",
  approved: "Aprovado",
  rejected: "Rejeitado",
  active: "Ativo",
  inactive: "Inativo",
  blocked: "Bloqueado",
  disabled: "Desativado",
  open: "Em andamento",
  completed: "Concluído",
  cancelled: "Cancelado",
  adjustment_pending: "Ajuste pendente",
  adjusted: "Ajustado",
  pending: "Pendente",
};

export const roleLabels: Record<string, string> = {
  admin: "Administrador",
  manager: "Gestor",
  member: "Membro",
};

export function statusLabel(status?: string | null) {
  if (!status) return "Não informado";
  return statusLabels[status] ?? status;
}

export function roleLabel(role?: string | null) {
  if (!role) return "Membro";
  return roleLabels[role] ?? role;
}

export function statusTone(status?: string | null): "neutral" | "success" | "warning" | "danger" | "info" {
  switch (status) {
    case "approved":
    case "active":
    case "completed":
    case "adjusted":
      return "success";
    case "pending":
    case "pending_email_verification":
    case "pending_admin_approval":
    case "open":
    case "adjustment_pending":
      return "warning";
    case "rejected":
    case "blocked":
    case "disabled":
    case "cancelled":
      return "danger";
    default:
      return "neutral";
  }
}
