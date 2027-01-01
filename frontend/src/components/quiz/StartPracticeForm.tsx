"use client";

import Link from "next/link";
import { useState } from "react";

import { Button, buttonClasses, Card } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError, friendlyMessage } from "@/lib/api/errors";
import type { Attempt } from "@/lib/api/practice";

export type PracticeSettings = {
  time_limit_minutes: number;
  reveal_answers: boolean;
  can_start: boolean;
  last_attempt: { id: string; score: number } | null;
};

export function StartPracticeForm({
  subchapterId,
  total,
  practice,
  activeId,
}: {
  subchapterId: string;
  total: number;
  practice: PracticeSettings;
  activeId?: string;
}) {
  const [count, setCount] = useState(5);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const sizes = [5, 10, 15, 20].filter((n) => n === 5 || n <= total);

  async function start() {
    setBusy(true);
    setError("");
    try {
      const attempt = await apiFetch<Attempt>("/attempts", {
        method: "POST",
        body: { subchapter_id: subchapterId, question_count: count },
      });
      // ponytail: muat penuh agar tidak ada state/cache router yang basi; ganti router.push bila terasa lambat.
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- sengaja muat penuh
      window.location.assign(`/latihan/${attempt.id}`);
    } catch (err) {
      setError(err instanceof ApiError ? friendlyMessage(err.code, err.message) : "Gagal memulai latihan.");
      setBusy(false);
    }
  }

  const resume = activeId && (
    <div className="flex flex-wrap items-center gap-3 rounded-lg bg-primary-50 p-3">
      <p className="font-semibold">Kamu punya latihan yang belum selesai</p>
      <Link href={`/latihan/${activeId}`} className={buttonClasses("secondary", "md")}>
        Lanjutkan
      </Link>
    </div>
  );

  if (!practice.can_start && practice.last_attempt) {
    return (
      <Card className="space-y-3">
        <p className="font-semibold">Kamu sudah mengerjakan latihan ini · Skor {practice.last_attempt.score}</p>
        <Link href={`/latihan/${practice.last_attempt.id}/hasil`} className={buttonClasses()}>
          Lihat hasil & pembahasan
        </Link>
      </Card>
    );
  }

  return (
    <Card className="space-y-4">
      {resume}
      <p className="font-semibold">Mode: Bertahap (Mudah → Sedang → HOTS)</p>
      <label className="flex flex-wrap items-center gap-2">
        Jumlah soal
        <select
          className="min-h-11 rounded-btn border border-slate-300 bg-card px-3"
          value={count}
          onChange={(e) => setCount(Number(e.target.value))}
        >
          {sizes.map((n) => (
            <option key={n}>{n}</option>
          ))}
        </select>
        <span className="text-sm text-slate-600">tersedia {total} soal</span>
      </label>
      <p>{practice.time_limit_minutes ? `Waktu: ${practice.time_limit_minutes} menit` : "Tanpa batas waktu"}</p>
      <p className="text-sm text-slate-600">
        {practice.reveal_answers
          ? "Kunci jawaban dan pembahasan ditampilkan setelah dikumpulkan. Latihan ini hanya bisa dikerjakan sekali."
          : "Setelah dikumpulkan kamu melihat jumlah benar dan salah. Kamu boleh mengulang."}
      </p>
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <Button onClick={start} loading={busy} disabled={total === 0}>
        Mulai Latihan
      </Button>
    </Card>
  );
}