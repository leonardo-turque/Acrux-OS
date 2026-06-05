export type PasswordRequirement = {
  id: "length" | "upper" | "lower" | "number" | "special";
  label: string;
  met: boolean;
};

export function passwordRequirements(password: string): PasswordRequirement[] {
  return [
    { id: "length", label: "Pelo menos 8 caracteres", met: password.length >= 8 },
    { id: "upper", label: "Uma letra maiúscula", met: /[A-Z]/.test(password) },
    { id: "lower", label: "Uma letra minúscula", met: /[a-z]/.test(password) },
    { id: "number", label: "Um número", met: /[0-9]/.test(password) },
    { id: "special", label: "Um caractere especial (! @ # $ % & * ? _ - . + =)", met: /[!@#$%&*?_\-.+=]/.test(password) },
  ];
}

export function passwordMeetsMinimum(password: string): boolean {
  return passwordRequirements(password).every((requirement) => requirement.met);
}

export function passwordStrengthMessage(password: string): string | null {
  const missing = passwordRequirements(password).find((requirement) => !requirement.met);
  if (!missing) return null;
  if (missing.id === "length") return "A senha precisa conter pelo menos 8 caracteres.";
  if (missing.id === "upper") return "Inclua pelo menos uma letra maiúscula.";
  if (missing.id === "lower") return "Inclua pelo menos uma letra minúscula.";
  if (missing.id === "number") return "Inclua pelo menos um número.";
  return "Inclua pelo menos um caractere especial.";
}

export function normalizeCPF(input: string): string {
  return input.replace(/\D/g, "");
}

export function formatCPF(input: string): string {
  const cpf = normalizeCPF(input).slice(0, 11);
  const parts = [
    cpf.slice(0, 3),
    cpf.slice(3, 6),
    cpf.slice(6, 9),
    cpf.slice(9, 11)
  ].filter(Boolean);

  if (parts.length === 0) return "";
  if (cpf.length <= 3) return parts[0] ?? "";
  if (cpf.length <= 6) return `${parts[0]}.${parts[1] ?? ""}`;
  if (cpf.length <= 9) return `${parts[0]}.${parts[1] ?? ""}.${parts[2] ?? ""}`;
  return `${parts[0]}.${parts[1] ?? ""}.${parts[2] ?? ""}-${parts[3] ?? ""}`;
}

export function cpfIsValid(input: string): boolean {
  const cpf = normalizeCPF(input);
  if (cpf.length !== 11) return false;
  if (/^(\d)\1+$/.test(cpf)) return false;

  const calcDigit = (partial: string, weightStart: number) => {
    let sum = 0;
    let weight = weightStart;
    for (const char of partial) {
      sum += Number(char) * weight;
      weight -= 1;
    }
    const result = (sum * 10) % 11;
    return result === 10 ? 0 : result;
  };

  const d1 = calcDigit(cpf.slice(0, 9), 10);
  const d2 = calcDigit(cpf.slice(0, 10), 11);
  return d1 === Number(cpf[9]) && d2 === Number(cpf[10]);
}

export function normalizePhone(input: string): string {
  let digits = input.replace(/\D/g, "");
  if (digits.startsWith("55") && (digits.length === 12 || digits.length === 13)) {
    digits = digits.slice(2);
  }
  return digits.slice(0, 11);
}

export function formatBRPhone(input: string): string {
  const phone = normalizePhone(input);
  if (phone.length <= 2) return phone;
  if (phone.length <= 6) return `(${phone.slice(0, 2)}) ${phone.slice(2)}`;
  if (phone.length <= 10) return `(${phone.slice(0, 2)}) ${phone.slice(2, 6)}-${phone.slice(6)}`;
  return `(${phone.slice(0, 2)}) ${phone.slice(2, 7)}-${phone.slice(7)}`;
}

export function phoneIsValid(input: string): boolean {
  const phone = normalizePhone(input);
  return (phone.length === 10 || phone.length === 11) && phone[0] !== "0";
}

export const MEMBER_EMAIL_DOMAIN = "robocep.com.br";

export function normalizeEmailLocalPart(input: string): string {
  return input.trim().toLowerCase();
}

export function emailLocalPartError(input: string): string | null {
  const value = input.trim();
  if (!value) return "Informe o usuário do email.";
  if (value.includes("@")) return "Digite apenas o usuário do email, sem @ ou domínio.";
  if (/\s/.test(value)) return "O usuário do email não pode ter espaços.";
  if (value.length > 64) return "O usuário do email deve ter no máximo 64 caracteres.";
  if (value.startsWith(".") || value.endsWith(".") || value.includes("..")) return "O usuário do email não pode começar, terminar ou repetir ponto.";
  if (!/^[a-z0-9._+-]+$/.test(value)) return "Use apenas letras, números, ponto, hífen, sublinhado ou +.";
  return null;
}

export function emailLocalPartIsValid(input: string): boolean {
  return emailLocalPartError(input) === null;
}

export function buildMemberEmail(localPart: string): string {
  return `${normalizeEmailLocalPart(localPart)}@${MEMBER_EMAIL_DOMAIN}`;
}

export function memberEmailLocalPart(emailOrLocalPart: string): string {
  const value = normalizeEmailLocalPart(emailOrLocalPart);
  const suffix = `@${MEMBER_EMAIL_DOMAIN}`;
  return value.endsWith(suffix) ? value.slice(0, -suffix.length) : value.split("@")[0] ?? value;
}

export function emailIsValid(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}
