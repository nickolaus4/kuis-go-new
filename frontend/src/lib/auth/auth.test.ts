import { describe, expect, it } from "vitest";

import { formatDateTime } from "@/lib/format";
import { registerSchema } from "@/lib/validation/auth";

import { destinationAfterLogin } from "./navigation";

describe("auth helpers", () => {
  it("menolak open redirect dan path lintas peran", () => {
    expect(destinationAfterLogin("STUDENT", "//evil.com")).toBe("/belajar");
    expect(destinationAfterLogin("STUDENT", "/\\evil.com")).toBe("/belajar");
    expect(destinationAfterLogin("STUDENT", "/admin/bab")).toBe("/belajar");
    expect(destinationAfterLogin("STUDENT", "/progres")).toBe("/progres");
    expect(destinationAfterLogin("ADMIN", "/admin/bab")).toBe("/admin/bab");
  });

  it("skema registrasi menghasilkan pesan per field", () => {
    const result = registerSchema.safeParse({
      name: "Budi",
      email: "salah",
      password: "123",
      confirmPassword: "456",
      guardianConsent: false,
    });
    const fields = result.error?.issues.map((i) => i.path[0]);
    expect(fields).toEqual(
      expect.arrayContaining(["email", "password", "gradeLevel", "guardianConsent"]),
    );
  });

  it("menolak konfirmasi kata sandi yang berbeda", () => {
    const result = registerSchema.safeParse({
      name: "Budi",
      email: "budi@mail.com",
      password: "rahasia123",
      confirmPassword: "rahasia124",
      gradeLevel: "8",
      guardianConsent: true,
    });
    expect(result.error?.issues.map((i) => i.path[0])).toEqual(["confirmPassword"]);
  });

  it("menampilkan WIB", () => {
    expect(formatDateTime("2026-12-13T09:00:00Z")).toContain("16.00");
  });
});
