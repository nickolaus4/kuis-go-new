"use client";

import Link from "next/link";
import { useState } from "react";

import { Card } from "@/components/ui";
import type { Progress } from "@/lib/api/practice";
import { formatDateTime } from "@/lib/format";

export function ChapterProgressList({ chapters }: { chapters: Progress["subchapters"] }) {
  const [grade, setGrade] = useState(0);
  const shown = chapters.filter((c) => !grade || c.grade_id === grade);

  return (
    <section className="space-y-3">
      <h2 className="text-xl font-bold">Semua subbab</h2>
      <label className="flex items-center gap-2">
        Filter kelas
        <select
          className="min-h-11 rounded-btn border border-slate-300 bg-card px-3"
          value={grade}
          onChange={(e) => setGrade(Number(e.target.value))}
        >
          <option value={0}>Semua kelas</option>
          {[7, 8, 9].map((g) => (
            <option key={g} value={g}>
              Kelas {g}
            </option>
          ))}
        </select>
      </label>
      {shown.length === 0 && <p>Belum ada latihan di kelas ini.</p>}
      <ul className="grid gap-4 md:grid-cols-2">
        {shown.map((c) => (
          <li key={c.subchapter_id} className="min-w-0">
            <Card className="h-full space-y-2">
              <h3 className="font-bold break-words">
                <Link href={`/belajar/subbab/${c.subchapter_id}`} className="inline-block py-2.5 underline">
                  {c.chapter_title} › {c.subchapter_title}
                </Link>
              </h3>
              <p>
                Terbaik {c.best_score} · Terakhir {c.last_score}
              </p>
              <progress
                className="w-full"
                max={100}
                value={c.accuracy_pct}
                aria-label={`Akurasi ${c.chapter_title} › ${c.subchapter_title}`}
              />
              <p className="text-sm text-slate-600">
                Akurasi {c.accuracy_pct.toLocaleString("id-ID")}% · {c.attempts_count} latihan ·{" "}
                {formatDateTime(c.last_attempt_at)}
              </p>
            </Card>
          </li>
        ))}
      </ul>
    </section>
  );
}
