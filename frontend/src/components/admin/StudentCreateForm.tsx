"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";

import { Alert, BackLink, Button, buttonClasses, Checkbox, ChoiceGroup, FormField, Input, PasswordInput, useToast } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { registerFieldMap, studentSchema, type StudentInput, type StudentValues } from "@/lib/validation/auth";

import { errorMessage, GRADES } from "./shared";
import { TemporaryPasswordDialog } from "./TemporaryPasswordDialog";

type Created = { student: { id: string }; temporary_password: string | null };

export function StudentCreateForm() {
  const router = useRouter();
  const toast = useToast();
  const [failure, setFailure] = useState<string>();
  const [created, setCreated] = useState<Created>();
  const [closed, setClosed] = useState(false);
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<StudentInput, unknown, StudentValues>({
    resolver: zodResolver(studentSchema),
    defaultValues: { name: "", email: "", password: "", guardianConsent: false },
  });

  async function onSubmit(values: StudentValues) {
    setFailure(undefined);
    try {
      const res = await apiFetch<Created>("/admin/students", {
        method: "POST",
        body: {
          name: values.name,
          email: values.email,
          grade_level: Number(values.gradeLevel),
          password: values.password || undefined,
          guardian_consent: values.guardianConsent,
        },
      });
      if (res.temporary_password) return setCreated(res);
      toast.success("Siswa ditambahkan");
      router.push(`/admin/siswa/${res.student.id}`);
    } catch (err) {
      if (err instanceof ApiError && err.code === "EMAIL_TAKEN") {
        return setError("email", { message: "Email sudah terdaftar." });
      }
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR") {
        for (const d of err.details) {
          const field = registerFieldMap[d.field] as keyof StudentInput | undefined;
          if (field) setError(field, { message: d.message });
        }
        return;
      }
      setFailure(errorMessage(err));
    }
  }

  return (
    <div className="max-w-xl space-y-5">
      <BackLink href="/admin/siswa" label="Kembali ke daftar siswa" />
      {created ? (
        <Alert tone="success">
          Akun dibuat.{" "}
          <Link href={`/admin/siswa/${created.student.id}`} className={buttonClasses("secondary")}>
            Lihat detail siswa
          </Link>
        </Alert>
      ) : (
        <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-5">
          {failure && <Alert tone="error">{failure}</Alert>}
          <FormField label="Nama lengkap" error={errors.name?.message}>
            <Input autoComplete="off" {...register("name")} />
          </FormField>
          <FormField label="Email" error={errors.email?.message}>
            <Input type="email" autoComplete="off" {...register("email")} />
          </FormField>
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
                options={GRADES.map((g) => ({ value: String(g), label: `Kelas ${g}` }))}
              />
            )}
          />
          <FormField label="Kata sandi awal (opsional)" hint="Kosongkan agar dibuat otomatis" error={errors.password?.message}>
            <PasswordInput autoComplete="new-password" {...register("password")} />
          </FormField>
          <Checkbox
            id="guardianConsent"
            error={errors.guardianConsent?.message}
            label={
              <>
                Orang tua/wali siswa sudah memberikan persetujuan penggunaan aplikasi (
                <Link href="/privasi" target="_blank" className="py-3 font-semibold underline">
                  kebijakan privasi
                </Link>
                )
              </>
            }
            {...register("guardianConsent")}
          />
          <Button type="submit" loading={isSubmitting}>
            Simpan siswa
          </Button>
        </form>
      )}
      <TemporaryPasswordDialog
        title="Akun dibuat"
        password={closed ? undefined : (created?.temporary_password ?? undefined)}
        onClose={() => setClosed(true)}
      />
    </div>
  );
}