"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";

import {
  Alert,
  Button,
  Checkbox,
  ChoiceGroup,
  FormField,
  Input,
  PasswordInput,
} from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError, friendlyMessage } from "@/lib/api/errors";
import { STUDENT_HOME } from "@/lib/auth/navigation";
import type { UserResponse } from "@/lib/auth/types";
import {
  registerFieldMap,
  registerSchema,
  type RegisterInput,
  type RegisterValues,
} from "@/lib/validation/auth";

export function RegisterForm() {
  const [formError, setFormError] = useState<string | null>(null);
  const [emailTaken, setEmailTaken] = useState(false);
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<RegisterInput, unknown, RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      name: "",
      email: "",
      password: "",
      confirmPassword: "",
      guardianConsent: false,
    },
  });

  async function onSubmit(values: RegisterValues) {
    setFormError(null);
    setEmailTaken(false);
    try {
      await apiFetch<UserResponse>("/auth/register", {
        method: "POST",
        body: {
          name: values.name,
          email: values.email,
          password: values.password,
          grade_level: Number(values.gradeLevel),
          guardian_consent: values.guardianConsent,
        },
      });
      window.location.assign(STUDENT_HOME);
    } catch (err) {
      if (err instanceof ApiError && err.code === "EMAIL_TAKEN") {
        setEmailTaken(true);
        setError("email", { message: "Email sudah terdaftar." });
        return;
      }
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR") {
        for (const d of err.details) {
          const field = registerFieldMap[d.field];
          if (field)
            setError(field, { message: d.message.charAt(0).toUpperCase() + d.message.slice(1) });
        }
        return;
      }
      setFormError(err instanceof ApiError ? err.message : friendlyMessage("INTERNAL_ERROR"));
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
      {formError && <Alert tone="error">{formError}</Alert>}

      <FormField label="Nama lengkap" error={errors.name?.message}>
        <Input autoComplete="name" {...register("name")} />
      </FormField>

      <div>
        <FormField label="Email" error={errors.email?.message}>
          <Input type="email" autoComplete="email" inputMode="email" {...register("email")} />
        </FormField>
        {emailTaken && (
          <p className="mt-1.5 text-sm text-slate-700">
            Sudah punya akun?{" "}
            <Link
              href="/masuk"
              className="py-3 font-semibold text-primary-600 underline underline-offset-4"
            >
              Masuk di sini
            </Link>
          </p>
        )}
      </div>

      <Controller
        control={control}
        name="gradeLevel"
        render={({ field, fieldState }) => (
          <ChoiceGroup
            name="gradeLevel"
            legend="Kelas"
            value={field.value}
            onChange={field.onChange}
            error={fieldState.error?.message}
            options={[
              { value: "7", label: "Kelas 7" },
              { value: "8", label: "Kelas 8" },
              { value: "9", label: "Kelas 9" },
            ]}
          />
        )}
      />

      <FormField label="Kata sandi" hint="Minimal 8 karakter." error={errors.password?.message}>
        <PasswordInput autoComplete="new-password" {...register("password")} />
      </FormField>

      <FormField label="Ulangi kata sandi" error={errors.confirmPassword?.message}>
        <PasswordInput autoComplete="new-password" {...register("confirmPassword")} />
      </FormField>

      <Checkbox
        id="guardianConsent"
        error={errors.guardianConsent?.message}
        label={
          <>
            Saya sudah mendapat izin orang tua/wali untuk memakai aplikasi ini, dan sudah membaca{" "}
            <Link
              href="/privasi"
              target="_blank"
              className="py-3 font-semibold text-primary-600 underline underline-offset-4"
            >
              kebijakan privasi
            </Link>
            .
          </>
        }
        {...register("guardianConsent")}
      />

      <Button type="submit" fullWidth size="lg" loading={isSubmitting}>
        Buat akun
      </Button>

      <p className="text-center text-sm text-slate-700">
        Sudah punya akun?{" "}
        <Link href="/masuk" className="py-3 font-semibold text-primary-600 underline underline-offset-4">
          Masuk
        </Link>
      </p>
    </form>
  );
}
