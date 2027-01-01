"use client";

import Link from "next/link";
import { useState } from "react";

import { Button, buttonClasses, Card } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Attempt, Review } from "@/lib/api/practice";

export function ResultSummary({
  review: { attempt, subchapter, answers_revealed },
  bestScore,
}: {
  review: Review;
  bestScore?: number;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const { score, correct_count, total_questions, duration_seconds, wrong_count, unanswered_count } = attempt;

  async function retry() {
    setBusy(true);
    setError("");
    try {
      const next = await apiFetch<Attempt>("/attempts", {
        method: "POST",
        body: {
          subchapter_id: subchapter.id,
          // API menerima minimal 5; subbab dengan soal lebih sedikit tetap memberi yang tersedia.
          question_count: Math.max(5, total_questions),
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
        {bestScore !== undefined && ` · Skor terbaik: ${bestScore}`}
      </p>
      {!answers_revealed && (
        <div>
          <p className="font-semibold">
            Benar {correct_count} · Salah {wrong_count + unanswered_count}
          </p>
          {unanswered_count > 0 && <p className="text-sm text-slate-600">termasuk {unanswered_count} tidak dijawab</p>}
          <p className="text-sm">Kunci jawaban tidak ditampilkan untuk latihan ini.</p>
        </div>
      )}
      {answers_revealed && <p className="text-sm">Latihan ini hanya bisa dikerjakan sekali.</p>}
      <p>
        {score >= 85
          ? "Mantap! 🎉"
          : score >= 70
            ? "Bagus, sedikit lagi!"
            : answers_revealed
              ? "Yuk pelajari pembahasannya"
              : "Yuk pelajari materinya lalu coba lagi"}
      </p>
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <div className="flex flex-col justify-center gap-2 sm:flex-row">
        {!answers_revealed && (
          <Button onClick={retry} loading={busy}>
            Ulangi latihan
          </Button>
        )}
        <Link href={`/belajar/subbab/${subchapter.id}`} className={buttonClasses("secondary")}>
          Kembali ke subbab
        </Link>
        <Link href="/progres" className={buttonClasses("ghost")}>
          Lihat progres
        </Link>
      </div>
    </Card>
  );
}
