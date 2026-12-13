"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";

import { Alert, Button, FormField, Input, PasswordInput } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError, friendlyMessage } from "@/lib/api/errors";
import { destinationAfterLogin } from "@/lib/auth/navigation";
import type { UserResponse } from "@/lib/auth/types";
import { loginSchema, type LoginValues } from "@/lib/validation/auth";

const MESSAGES: Record<string, string> = {
  INVALID_CREDENTIALS: "Email atau kata sandi salah.",
  NOT_ADMIN: "Akun ini bukan akun admin.",
  ACCOUNT_DISABLED: "Akun dinonaktifkan. Hubungi admin.",
};

/** Form masuk untuk portal siswa ("student") maupun admin ("admin"). */
export function LoginForm({ portal }: { portal: "student" | "admin" }) {
  const next = useSearchParams().get("next");
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<LoginValues>({ resolver: zodResolver(loginSchema) });

  async function onSubmit(values: LoginValues) {
    setFormError(null);
    try {
      const { user } = await apiFetch<UserResponse>("/auth/login", {
        method: "POST",
        body: { ...values, ...(portal === "admin" ? { portal: "admin" } : {}) },
      });
      // Navigasi penuh: memastikan semua halaman dirender ulang dengan sesi baru.
      window.location.assign(destinationAfterLogin(user.role, next));
    } catch (err) {
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR") {
        for (const d of err.details) {
          if (d.field === "email" || d.field === "password")
            setError(d.field, { message: d.message });
        }
        return;
      }
      const code = err instanceof ApiError ? err.code : "INTERNAL_ERROR";
      setFormError(
        MESSAGES[code] ?? (err instanceof ApiError ? err.message : friendlyMessage(code)),
      );
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
      {formError && <Alert tone="error">{formError}</Alert>}

      <FormField label="Email" error={errors.email?.message}>
        <Input type="email" autoComplete="email" inputMode="email" {...register("email")} />
      </FormField>

      <FormField label="Kata sandi" error={errors.password?.message}>
        <PasswordInput autoComplete="current-password" {...register("password")} />
      </FormField>

      <Button type="submit" fullWidth size="lg" loading={isSubmitting}>
        Masuk
      </Button>

      {portal === "student" && (
        <p className="text-center text-sm text-slate-700">
          Belum punya akun?{" "}
          <Link
            href="/daftar"
            className="font-semibold text-primary-600 underline underline-offset-4"
          >
            Daftar gratis
          </Link>
        </p>
      )}
    </form>
  );
}
