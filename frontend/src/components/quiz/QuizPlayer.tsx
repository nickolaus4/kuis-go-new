"use client";

import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";

import { QuestionView } from "@/components/content/QuestionView";
import { Button, ConfirmDialog } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import type { Attempt } from "@/lib/api/practice";

import { QuestionNav } from "./QuestionNav";
import { SaveIndicator } from "./SaveIndicator";
import { Timer } from "./Timer";
import { useAutosave } from "./useAutosave";

function subscribeOnline(onChange: () => void) {
  window.addEventListener("online", onChange);
  window.addEventListener("offline", onChange);
  return () => {
    window.removeEventListener("online", onChange);
    window.removeEventListener("offline", onChange);
  };
}

export function QuizPlayer({ attempt }: { attempt: Attempt }) {
  const { id, questions } = attempt;
  const { answers, saves, save, flush } = useAutosave(attempt);
  const [index, setIndex] = useState(0);
  const [confirm, setConfirm] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [timeUp, setTimeUp] = useState(false);
  const [error, setError] = useState("");
  const online = useSyncExternalStore(
    subscribeOnline,
    () => navigator.onLine,
    () => true,
  );
  // Sebelum hydration, klik radio mencentang opsi tanpa menyimpan jawaban.
  const hydrated = useSyncExternalStore(
    subscribeOnline,
    () => true,
    () => false,
  );
  const sent = useRef(false);
  const expired = useRef(false);
  const question = questions[index]!; // index selalu dijepit ke rentang soal
  const answered = questions.map((q) => q.id in answers);
  const empty = answered.filter((done) => !done).length;
  const failed = Object.keys(saves).filter((k) => saves[k] === "failed");

  const submit = useCallback(
    async (auto: boolean) => {
      if (sent.current) return;
      sent.current = true;
      setSubmitting(true);
      setError("");
      const saved = await flush();
      try {
        // Jangan diam-diam membuang jawaban yang gagal tersimpan (kecuali waktu habis).
        if (!auto && !expired.current && !saved) throw new Error("unsaved");
        await apiFetch(`/attempts/${id}/submit`, { method: "POST", body: {} });
        // Muat penuh: state player tidak boleh tersisa saat tombol Kembali.
        window.location.replace(`/latihan/${id}/hasil`);
      } catch {
        sent.current = false;
        setSubmitting(false);
        setConfirm(false);
        setError("Belum bisa mengumpulkan. Pastikan semua jawaban tersimpan lalu coba lagi.");
      }
    },
    [id, flush],
  );

  const expire = useCallback(() => {
    expired.current = true;
    setTimeUp(true);
    void submit(true);
  }, [submit]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.ctrlKey || e.metaKey || e.altKey || confirm || submitting || timeUp) return;
      if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
        e.preventDefault();
        const step = e.key === "ArrowLeft" ? -1 : 1;
        setIndex((i) => Math.min(questions.length - 1, Math.max(0, i + step)));
        return;
      }
      const key = e.key.toUpperCase();
      const option = question.options.find((o, i) => o.label === key || String(i + 1) === key);
      if (option && !e.repeat) save(question.id, option.id);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [confirm, submitting, timeUp, question, questions.length, save]);

  return (
    <div className="min-w-0 space-y-4">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0">
          <h1 className="text-xl font-extrabold break-words text-primary-700">
            {attempt.subchapter.title}
          </h1>
          <p>
            Soal {index + 1} dari {questions.length}
          </p>
        </div>
        {attempt.expires_at && (
          <Timer
            expiresAt={attempt.expires_at}
            serverTime={attempt.server_time}
            onExpire={expire}
          />
        )}
      </header>
      <progress
        className="w-full"
        max={questions.length}
        value={questions.length - empty}
        aria-label="Soal terjawab"
      />
      {!online && (
        <p role="alert" className="rounded-lg bg-slate-200 p-3 font-semibold">
          Koneksi terputus
        </p>
      )}
      {timeUp && <p role="status">Waktu habis. Jawabanmu dikumpulkan otomatis.</p>}
      {error && (
        <p role="alert" className="text-danger">
          {error}
        </p>
      )}
      <QuestionView
        key={question.id}
        mode="answer"
        question_md={question.question_md}
        image_url={question.image_url}
        options={question.options}
        selectedOptionId={answers[question.id]}
        onSelect={!hydrated || timeUp || submitting ? undefined : (o) => save(question.id, o)}
      />
      <SaveIndicator
        state={saves[question.id]}
        failed={failed.length > 0}
        onRetry={() => failed.forEach((q) => save(q, answers[q]!))}
      />
      <QuestionNav answered={answered} index={index} onChange={setIndex} />
      <Button fullWidth loading={submitting} onClick={() => setConfirm(true)}>
        Kumpulkan
      </Button>
      <ConfirmDialog
        open={confirm}
        title="Kumpulkan jawaban?"
        description={
          empty
            ? `Masih ada ${empty} soal belum dijawab. Kumpulkan sekarang?`
            : "Semua soal sudah dijawab."
        }
        confirmLabel="Ya, kumpulkan"
        loading={submitting}
        onConfirm={() => void submit(false)}
        onCancel={() => setConfirm(false)}
      />
    </div>
  );
}
