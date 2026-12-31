"use client";

import { useState } from "react";

import { Alert, Badge, Button, Card, ConfirmDialog, Select, Spinner } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { formatDateTime } from "@/lib/format";

import { PremiumSection, type Grant } from "./PremiumSection";
import { errorMessage, GRADES, useLoad } from "./shared";
import { StudentHistory, type History } from "./StudentHistory";
import type { Student } from "./StudentList";

export function StudentDetail({ id }: { id: string }) {
  const path = `/admin/students/${id}`;
  const { data, error, reload } = useLoad<History & { student: Student; premium_grants: Grant[] }>(
    path,
    apiFetch,
  );
  const [confirm, setConfirm] = useState<"active" | "password">();
  const [password, setPassword] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string>();

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setFailure(undefined);
    try {
      await action();
    } catch (err) {
      setFailure(errorMessage(err));
    }
    setBusy(false);
    setConfirm(undefined);
  }

  const update = (body: { is_active?: boolean; grade_level?: number }) =>
    run(async () => {
      await apiFetch(path, { method: "PATCH", body });
      reload();
    });

  const resetPassword = () =>
    run(async () => {
      const res = await apiFetch<{ temporary_password: string }>(`${path}/reset-password`, {
        method: "POST",
      });
      setPassword(res.temporary_password);
    });

  if (error) return <Alert tone="error">{error}</Alert>;
  if (!data) return <Spinner />;
  const s = data.student;

  return (
    <div className="space-y-6">
      {failure && <Alert tone="error">{failure}</Alert>}
      <Card className="space-y-3">
        <h1 className="text-2xl font-extrabold break-words text-primary-700">{s.name}</h1>
        <p className="break-words text-slate-700">{s.email}</p>
        <p className="text-sm text-slate-600">
          Daftar {formatDateTime(s.created_at)} · Login terakhir{" "}
          {s.last_login_at ? formatDateTime(s.last_login_at) : "belum pernah"}
        </p>
        <div className="flex flex-wrap items-center gap-3">
          <Badge tone={s.is_active ? "success" : "danger"}>
            {s.is_active ? "Aktif" : "Nonaktif"}
          </Badge>
          <Select
            aria-label="Kelas siswa"
            className="w-auto"
            value={s.grade_level ?? ""}
            disabled={busy}
            onChange={(e) => update({ grade_level: Number(e.target.value) })}
          >
            {GRADES.map((g) => (
              <option key={g} value={g}>
                Kelas {g}
              </option>
            ))}
          </Select>
          <Button variant="secondary" onClick={() => setConfirm("active")}>
            {s.is_active ? "Nonaktifkan" : "Aktifkan"}
          </Button>
          <Button variant="secondary" onClick={() => setConfirm("password")}>
            Reset password
          </Button>
        </div>
      </Card>

      <PremiumSection path={path} grants={data.premium_grants} reload={reload} />

      <StudentHistory progress={data.progress} attempts={data.attempts} />

      <ConfirmDialog
        open={confirm === "active"}
        title={s.is_active ? "Nonaktifkan siswa?" : "Aktifkan siswa?"}
        description={s.is_active ? "Semua sesi siswa langsung berakhir." : undefined}
        confirmLabel={s.is_active ? "Ya, nonaktifkan" : "Ya, aktifkan"}
        tone={s.is_active ? "danger" : "primary"}
        loading={busy}
        onCancel={() => setConfirm(undefined)}
        onConfirm={() => update({ is_active: !s.is_active })}
      />
      <ConfirmDialog
        open={confirm === "password"}
        title="Reset password?"
        description="Password lama tidak berlaku lagi dan semua sesi siswa berakhir."
        confirmLabel="Ya, reset"
        tone="danger"
        loading={busy}
        onCancel={() => setConfirm(undefined)}
        onConfirm={resetPassword}
      />
      <ConfirmDialog
        open={password !== undefined}
        title="Password sementara"
        description={
          <>
            <code className="block text-xl font-bold select-all" data-testid="temporary-password">
              {password}
            </code>
            <p className="mt-2">Catat dan berikan ke siswa; tidak akan ditampilkan lagi.</p>
          </>
        }
        confirmLabel="Salin"
        cancelLabel="Tutup"
        tone="primary"
        onCancel={() => setPassword(undefined)}
        // ponytail: clipboard butuh HTTPS/localhost; teks tetap bisa dipilih manual (select-all).
        onConfirm={() => void navigator.clipboard?.writeText(password ?? "")}
      />
    </div>
  );
}
