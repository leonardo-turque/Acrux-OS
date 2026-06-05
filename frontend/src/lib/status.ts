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
  ok: "Operacional",
  configured: "Configurado",
  error: "Indisponível",
  ready: "Pronto",
  warming_up: "Iniciando",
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
    case "ok":
    case "configured":
    case "ready":
      return "success";
    case "pending":
    case "pending_email_verification":
    case "pending_admin_approval":
    case "open":
    case "adjustment_pending":
    case "warming_up":
      return "warning";
    case "rejected":
    case "blocked":
    case "disabled":
    case "cancelled":
    case "error":
      return "danger";
    default:
      return "neutral";
  }
}
