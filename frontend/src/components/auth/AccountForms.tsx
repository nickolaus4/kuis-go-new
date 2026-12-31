"use client";

import { useState, type FormEvent } from "react";

import { Alert, Button, Card, FormField, Input, PasswordInput, Select } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError, friendlyMessage } from "@/lib/api/errors";
import type { User } from "@/lib/auth/types";

/** Kirim isi form; kembalikan error per field dari server (validasi ada di backend). */
function useSubmit(send: (data: Record<string, string>, form: HTMLFormElement) => Promise<void>) {
  const [busy, setBusy] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    setBusy(true);
    setErrors({});
    try {
      await send(Object.fromEntries(new FormData(form)) as Record<string, string>, form);
    } catch (err) {
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR") {
        setErrors(Object.fromEntries(err.details.map((d) => [d.field, d.message])));
      } else {
        setErrors({
          form: err instanceof ApiError ? err.message : friendlyMessage("INTERNAL_ERROR"),
        });
      }
    }
    setBusy(false);
  }

  return { busy, errors, onSubmit };
}

export function AccountForms({ user }: { user: User }) {
  const profile = useSubmit(async (data) => {
    await apiFetch("/me", {
      method: "PATCH",
      body: {
        name: data.name,
        grade_level: data.grade_level ? Number(data.grade_level) : undefined,
      },
    });
    // Muat ulang penuh: header dan halaman lain harus memakai profil baru.
    window.location.reload();
  });
  const [changed, setChanged] = useState(false);
  const password = useSubmit(async (data, form) => {
    setChanged(false);
    await apiFetch("/me/password", { method: "PUT", body: data });
    form.reset();
    setChanged(true);
  });

  return (
    <div className="max-w-md space-y-6">
      <Card>
        <form onSubmit={profile.onSubmit} noValidate className="space-y-4">
          <h2 className="text-xl font-bold">Profil</h2>
          {profile.errors.form && <Alert tone="error">{profile.errors.form}</Alert>}
          <FormField label="Nama" error={profile.errors.name}>
            <Input name="name" autoComplete="name" defaultValue={user.name} />
          </FormField>
          {user.role === "STUDENT" && (
            <FormField label="Kelas" error={profile.errors.grade_level}>
              <Select name="grade_level" defaultValue={user.grade_level ?? 7}>
                <option value="7">Kelas 7</option>
                <option value="8">Kelas 8</option>
                <option value="9">Kelas 9</option>
              </Select>
            </FormField>
          )}
          <Button type="submit" loading={profile.busy}>
            Simpan profil
          </Button>
        </form>
      </Card>
      <Card>
        <form onSubmit={password.onSubmit} noValidate className="space-y-4">
          <h2 className="text-xl font-bold">Ganti kata sandi</h2>
          {password.errors.form && <Alert tone="error">{password.errors.form}</Alert>}
          {changed && <Alert tone="success">Kata sandi diganti.</Alert>}
          <FormField label="Kata sandi saat ini" error={password.errors.current_password}>
            <PasswordInput name="current_password" autoComplete="current-password" />
          </FormField>
          <FormField
            label="Kata sandi baru"
            hint="Minimal 8 karakter."
            error={password.errors.new_password}
          >
            <PasswordInput name="new_password" autoComplete="new-password" />
          </FormField>
          <Button type="submit" loading={password.busy}>
            Ganti kata sandi
          </Button>
        </form>
      </Card>
    </div>
  );
}
