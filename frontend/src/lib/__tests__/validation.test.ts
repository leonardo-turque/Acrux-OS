import { describe, expect, it } from "vitest";
import { buildMemberEmail, cpfIsValid, emailLocalPartError, formatCPF, memberEmailLocalPart, normalizeCPF, passwordMeetsMinimum, passwordRequirements } from "../validation";

describe("passwordMeetsMinimum", () => {
  it("accepts strong password", () => {
    expect(passwordMeetsMinimum("Acrux#26")).toBe(true);
  });

  it("rejects weak password", () => {
    expect(passwordMeetsMinimum("abc")).toBe(false);
  });

  it("tracks each password requirement", () => {
    const requirements = passwordRequirements("acrux2026");
    expect(requirements.find((item) => item.id === "upper")?.met).toBe(false);
    expect(requirements.find((item) => item.id === "special")?.met).toBe(false);
  });
});

describe("member email helpers", () => {
  it("builds robocep institutional email from local part", () => {
    expect(buildMemberEmail("Leonardo.Turque")).toBe("leonardo.turque@robocep.com.br");
  });

  it("rejects domains in institutional local part", () => {
    expect(emailLocalPartError("leonardo@gmail.com")).toContain("sem @");
  });

  it("extracts local part from institutional email", () => {
    expect(memberEmailLocalPart("leonardo.turque@robocep.com.br")).toBe("leonardo.turque");
  });
});

describe("cpf helpers", () => {
  it("normalizes cpf digits", () => {
    expect(normalizeCPF("529.982.247-25")).toBe("52998224725");
  });

  it("formats cpf", () => {
    expect(formatCPF("52998224725")).toBe("529.982.247-25");
  });

  it("accepts valid cpf", () => {
    expect(cpfIsValid("529.982.247-25")).toBe(true);
  });

  it("rejects invalid cpf", () => {
    expect(cpfIsValid("111.111.111-11")).toBe(false);
  });
});
