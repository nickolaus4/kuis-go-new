"use client";

import Link from "next/link";
import { useState } from "react";

import { Button, buttonClasses, Card } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Attempt, Review } from "@/lib/api/practice";

export function ResultSummary({
  review: { attempt, chapter },
  bestScore,
  timed,
}: {
  review: Review;
  bestScore?: number;
  timed: boolean;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const { score, correct_count, total_questions, duration_seconds } = attempt;

  async function retry() {
    setBusy(true);
    setError("");
    try {
      const next = await apiFetch<Attempt>("/attempts", {
        method: "POST",
        body: {
          chapter_id: chapter.id,
          difficulty_mode: attempt.difficulty_mode,
          // API menerima minimal 5; bab dengan soal lebih sedikit tetap memberi yang tersedia.
          question_count: Math.max(5, total_questions),
          timed,
        },
      });
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- sengaja muat penuh
      window.location.assign(`/latihan/${next.id}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Gagal memulai latihan.");
      setBusy(false);
    }
  }

  return (
    <Card className="space-y-3 border-t-4 border-t-gold-500 text-center">
      <p className="text-6xl font-extrabold text-primary-700">{score}</p>
      <p className="font-semibold">
        {correct_count} dari {total_questions} benar
      </p>
      <p className="text-sm text-slate-600">
        Durasi {Math.floor(duration_seconds / 60)} menit {duration_seconds % 60} detik
        {bestScore !== undefined && ` · Skor terbaik bab: ${bestScore}`}
      </p>
      <p>
        {score >= 85
          ? "Mantap! 🎉"
          : score >= 70
            ? "Bagus, sedikit lagi!"
            : "Yuk pelajari pembahasan lalu coba lagi"}
      </p>
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <div className="flex flex-col justify-center gap-2 sm:flex-row">
        <Button onClick={retry} loading={busy}>
          Ulangi latihan
        </Button>
        <Link href={`/belajar/bab/${chapter.id}`} className={buttonClasses("secondary")}>
          Kembali ke bab
        </Link>
        <Link href="/progres" className={buttonClasses("ghost")}>
          Lihat progres
        </Link>
      </div>
    </Card>
  );
}
