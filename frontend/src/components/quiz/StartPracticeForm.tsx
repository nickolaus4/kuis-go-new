"use client";

import Link from "next/link";
import { useState } from "react";

import { Button, buttonClasses, Card, Checkbox } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Attempt, DifficultyMode } from "@/lib/api/practice";

const MODES: [DifficultyMode, string][] = [
  ["MIXED", "Bertahap"],
  ["EASY", "Mudah"],
  ["MEDIUM", "Sedang"],
  ["HOTS", "HOTS"],
];

export function StartPracticeForm({
  chapterId,
  counts,
  activeId,
}: {
  chapterId: string;
  counts: { EASY: number; MEDIUM: number; HOTS: number; total: number };
  activeId?: string;
}) {
  const [mode, setMode] = useState<DifficultyMode>("MIXED");
  const [count, setCount] = useState(5);
  const [timed, setTimed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const available = (m: DifficultyMode) => (m === "MIXED" ? counts.total : counts[m]);
  const sizes = [5, 10, 15, 20].filter((n) => n === 5 || n <= available(mode));
  const size = sizes.includes(count) ? count : sizes[sizes.length - 1]!;

  async function start() {
    setBusy(true);
    setError("");
    try {
      const attempt = await apiFetch<Attempt>("/attempts", {
        method: "POST",
        body: { chapter_id: chapterId, difficulty_mode: mode, question_count: size, timed },
      });
      // ponytail: muat penuh agar tidak ada state/cache router yang basi; ganti router.push bila terasa lambat.
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- sengaja muat penuh
      window.location.assign(`/latihan/${attempt.id}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Gagal memulai latihan.");
      setBusy(false);
    }
  }

  return (
    <Card className="space-y-4">
      {activeId && (
        <div className="flex flex-wrap items-center gap-3 rounded-lg bg-primary-50 p-3">
          <p className="font-semibold">Kamu punya latihan yang belum selesai</p>
          <Link href={`/latihan/${activeId}`} className={buttonClasses("secondary", "md")}>
            Lanjutkan
          </Link>
        </div>
      )}
      <fieldset className="space-y-2">
        <legend className="font-semibold">Mode latihan</legend>
        {MODES.map(([value, label]) => (
          <label key={value} className="flex min-h-11 items-center gap-2">
            <input
              type="radio"
              name="mode"
              checked={mode === value}
              disabled={available(value) === 0}
              onChange={() => setMode(value)}
            />
            {label} ({available(value)} soal)
          </label>
        ))}
      </fieldset>
      <label className="flex flex-wrap items-center gap-2">
        Jumlah soal
        <select
          className="min-h-11 rounded-btn border border-slate-300 bg-card px-3"
          value={size}
          onChange={(e) => setCount(Number(e.target.value))}
        >
          {sizes.map((n) => (
            <option key={n}>{n}</option>
          ))}
        </select>
        <span className="text-sm text-slate-600">tersedia {available(mode)} soal</span>
      </label>
      <Checkbox
        id="timed"
        label={`Pakai timer (${(Math.min(size, available(mode)) * 1.5).toLocaleString("id-ID")} menit)`}
        checked={timed}
        onChange={(e) => setTimed(e.target.checked)}
      />
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <Button onClick={start} loading={busy} disabled={available(mode) === 0}>
        Mulai Latihan
      </Button>
    </Card>
  );
}
