export function passwordMeetsMinimum(password: string): boolean {
  const hasLength = password.length >= 10;
  const hasUpper = /[A-Z]/.test(password);
  const hasLower = /[a-z]/.test(password);
  const hasNumber = /[0-9]/.test(password);
  const hasSymbol = /[^A-Za-z0-9]/.test(password);
  return hasLength && hasUpper && hasLower && hasNumber && hasSymbol;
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

export const SIRIUS_EMAIL_DOMAIN = "siriusrobocep.com";

export function normalizeEmailLocalPart(input: string): string {
  return input.toLowerCase();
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

export function buildSiriusEmail(localPart: string): string {
  return `${localPart.trim().toLowerCase()}@${SIRIUS_EMAIL_DOMAIN}`;
}

export function emailIsValid(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}
