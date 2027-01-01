import { z } from "zod";

const email = z.string().trim().toLowerCase().pipe(z.email("Format email tidak valid"));

export const loginSchema = z.object({
  email,
  password: z.string().min(1, "Kata sandi wajib diisi"),
});
export type LoginValues = z.output<typeof loginSchema>;

export const registerSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, "Nama minimal 2 karakter")
      .max(100, "Nama maksimal 100 karakter"),
    email,
    password: z
      .string()
      .min(8, "Kata sandi minimal 8 karakter")
      .refine((v) => new TextEncoder().encode(v).length <= 72, "Kata sandi terlalu panjang"),
    confirmPassword: z.string(),
    gradeLevel: z.enum(["7", "8", "9"], "Pilih kelasmu"),
    guardianConsent: z.boolean().refine((v) => v, "Persetujuan orang tua/wali wajib dicentang"),
  })
  .refine((v) => v.password === v.confirmPassword, {
    path: ["confirmPassword"],
    message: "Konfirmasi kata sandi tidak sama",
  });
export type RegisterInput = z.input<typeof registerSchema>;
export type RegisterValues = z.output<typeof registerSchema>;

/** Nama field backend → nama field form. */
export const registerFieldMap: Record<string, keyof RegisterInput> = {
  name: "name",
  email: "email",
  password: "password",
  grade_level: "gradeLevel",
  guardian_consent: "guardianConsent",
};

const { name, guardianConsent, gradeLevel, password } = registerSchema.shape;

export const studentSchema = z.object({
  name,
  email,
  gradeLevel,
  password: z.union([z.literal(""), password]),
  guardianConsent,
});
export type StudentInput = z.input<typeof studentSchema>;
export type StudentValues = z.output<typeof studentSchema>;