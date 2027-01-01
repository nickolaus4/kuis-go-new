"use client";

import { useState, useSyncExternalStore } from "react";

import { QuestionView } from "@/components/content/QuestionView";
import { Button, EmptyState } from "@/components/ui";
import type { ReviewItem } from "@/lib/api/practice";

const FILTERS: [string, (i: ReviewItem) => boolean][] = [
  ["Semua", () => true],
  ["Salah", (i) => !i.is_correct && i.selected_option_id !== null],
  ["Benar", (i) => i.is_correct],
  ["Tidak dijawab", (i) => i.selected_option_id === null],
];

const MOBILE = "(max-width: 639px)";

function subscribe(onChange: () => void) {
  const query = window.matchMedia(MOBILE);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

export function ReviewList({ items }: { items: ReviewItem[] }) {
  const [filter, setFilter] = useState(0);
  const mobile = useSyncExternalStore(
    subscribe,
    () => window.matchMedia(MOBILE).matches,
    () => false,
  );
  const shown = items.filter(FILTERS[filter]![1]);
  const firstWrong = items.find(FILTERS[1]![1])?.question_id;

  return (
    <section className="space-y-4">
      <h2 className="text-xl font-bold">Pembahasan soal</h2>
      <div role="group" aria-label="Filter pembahasan" className="flex flex-wrap gap-2">
        {FILTERS.map(([name, match], i) => (
          <Button
            key={name}
            variant={filter === i ? "primary" : "secondary"}
            aria-pressed={filter === i}
            onClick={() => setFilter(i)}
          >
            {name} ({items.filter(match).length})
          </Button>
        ))}
      </div>
      {shown.length === 0 && <EmptyState title="Tidak ada soal di kategori ini" />}
      {shown.map((item) => (
        <details
          key={`${item.question_id}-${mobile}`}
          open={!mobile || item.question_id === firstWrong}
          className="rounded-card border border-slate-200 bg-card p-4 shadow-card"
        >
          <summary className="cursor-pointer py-2.5 font-semibold">
            Soal {item.position} ·{" "}
            {item.is_correct ? "✓ Benar" : item.selected_option_id ? "✗ Salah" : "– Tidak dijawab"}
          </summary>
          <div className="mt-3 space-y-3">
            {item.key_changed && (
              <p className="rounded-lg bg-warning-50 p-3 text-warning">
                Kunci jawaban soal ini telah diperbarui guru
              </p>
            )}
            <QuestionView
              mode="review"
              question_md={item.question_md}
              image_url={item.image_url}
              options={item.options}
              selectedOptionId={item.selected_option_id ?? undefined}
              correctOptionId={item.options.find((o) => o.is_correct)?.id}
              explanation_md={item.explanation_md}
              explanation_video_id={item.explanation_youtube_id}
            />
          </div>
        </details>
      ))}
    </section>
  );
}
