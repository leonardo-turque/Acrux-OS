import { describe, expect, it } from "vitest";
import { cpfIsValid, formatCPF, normalizeCPF, passwordMeetsMinimum } from "../validation";

describe("passwordMeetsMinimum", () => {
  it("accepts strong password", () => {
    expect(passwordMeetsMinimum("Sirius#2026")).toBe(true);
  });

  it("rejects weak password", () => {
    expect(passwordMeetsMinimum("abc")).toBe(false);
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
