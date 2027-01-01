"use client";

import { useState } from "react";

import { cn } from "@/lib/cn";

const OPTIONS = [
  { id: "a", label: "A", text: "6 m" },
  { id: "b", label: "B", text: "8 m" },
  { id: "c", label: "C", text: "12 m" },
  { id: "d", label: "D", text: "16 m" },
];
const CORRECT = "b";

/**
 * Contoh soal yang bisa langsung dicoba di halaman depan: memperlihatkan alur inti
 * aplikasi (jawab → tahu benar/salah → baca pembahasan) tanpa harus mendaftar.
 */
export function SampleQuestion() {
  const [picked, setPicked] = useState<string | null>(null);
  const answered = picked !== null;
  const correct = picked === CORRECT;

  return (
    <section
      aria-labelledby="contoh-soal"
      className="relative rounded-card border-t-4 border-gold-500 bg-card p-5 text-slate-900 shadow-card sm:p-6"
      data-testid="sample-question"
    >
      <div className="flex flex-wrap items-center gap-2 text-xs font-semibold text-primary-700">
        <span className="rounded-md bg-primary-50 px-2 py-1">Kelas 8</span>
        <span className="rounded-md bg-primary-50 px-2 py-1">Teorema Pythagoras</span>
        <span className="rounded-md bg-primary-50 px-2 py-1">Sedang</span>
      </div>

      <h2 id="contoh-soal" className="mt-4 text-lg leading-relaxed font-semibold text-slate-900">
        Tangga sepanjang 10 m bersandar pada tembok. Kaki tangga berjarak 6 m dari tembok. Berapa
        tinggi ujung tangga di tembok?
      </h2>

      <div role="group" aria-label="Pilihan jawaban" className="mt-4 grid grid-cols-2 gap-2">
        {OPTIONS.map((opt) => {
          const isPicked = picked === opt.id;
          const isKey = answered && opt.id === CORRECT;
          return (
            <button
              key={opt.id}
              type="button"
              disabled={answered}
              aria-pressed={isPicked}
              onClick={() => setPicked(opt.id)}
              className={cn(
                "flex min-h-12 items-center gap-3 rounded-lg border-2 px-3 text-left font-semibold transition-colors",
                !answered && "border-slate-200 hover:border-primary-500 hover:bg-primary-50",
                answered && !isKey && !isPicked && "border-slate-200 text-slate-400",
                isKey && "border-success bg-success-50 text-success",
                isPicked && !correct && "border-danger bg-danger-50 text-danger",
              )}
            >
              <span
                aria-hidden
                className={cn(
                  "grid size-7 shrink-0 place-items-center rounded-md border-2 border-current text-sm",
                  isKey && "border-success bg-marker text-primary-800",
                )}
              >
                {opt.label}
              </span>
              {opt.text}
            </button>
          );
        })}
      </div>

      <div aria-live="polite">
        {answered && (
          <div className="mt-5 border-t-2 border-dashed border-primary-100 pt-4">
            <p className={cn("font-bold", correct ? "text-success" : "text-danger")}>
              {correct ? "Benar! Jawabannya 8 m." : "Belum tepat. Jawabannya 8 m."}
            </p>
            <p className="mt-2 text-sm font-semibold text-slate-700">Pembahasan</p>
            <ol className="mt-1 space-y-1 text-[0.95rem] text-slate-800">
              <li>
                Tangga, tembok, dan tanah membentuk segitiga siku-siku dengan sisi miring 10 m.
              </li>
              <li>
                <span className="bg-marker px-1 font-semibold">t² = 10² − 6² = 100 − 36 = 64</span>
              </li>
              <li>t = √64 = 8, jadi tinggi ujung tangga 8 m.</li>
            </ol>
            <button
              type="button"
              onClick={() => setPicked(null)}
              className="mt-2 inline-flex min-h-11 items-center text-sm font-semibold text-primary-600 underline underline-offset-4 hover:text-primary-800"
            >
              Coba lagi
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
