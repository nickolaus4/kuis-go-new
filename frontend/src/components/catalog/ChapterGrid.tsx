"use client";

import Link from "next/link";
import { useState } from "react";

import { Badge, Card, Checkbox, EmptyState, Input } from "@/components/ui";

export type CatalogChapter = {
  id: string;
  title: string;
  sort_order: number;
  has_video: boolean;
  subchapter_count: number;
  locked_count: number;
};

export function ChapterGrid({
  chapters,
  attempted = {},
}: {
  chapters: CatalogChapter[];
  attempted?: Record<string, number>;
}) {
  const [query, setQuery] = useState("");
  const [videoOnly, setVideoOnly] = useState(false);
  const needle = query.trim().toLowerCase();
  // Nomor bab = posisi di daftar penuh, tidak berubah saat difilter.
  const shown = chapters
    .map((chapter, i) => ({ ...chapter, number: i + 1 }))
    .filter((c) => c.title.toLowerCase().includes(needle) && (!videoOnly || c.has_video));

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
        <Input
          type="search"
          aria-label="Cari judul bab"
          placeholder="Cari judul bab"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          className="sm:max-w-xs"
        />
        <Checkbox
          id="video-only"
          label="Punya video"
          checked={videoOnly}
          onChange={(e) => setVideoOnly(e.target.checked)}
        />
      </div>

      {shown.length === 0 ? (
        <EmptyState
          title={chapters.length ? "Tidak ada bab yang cocok" : "Belum ada bab"}
          description={
            chapters.length
              ? "Ubah kata pencarian atau matikan filter video."
              : "Bab akan muncul di sini setelah guru menerbitkannya."
          }
        />
      ) : (
        <ul className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {shown.map((c) => (
            <li key={c.id} className="min-w-0">
              <Link href={`/belajar/bab/${c.id}`} className="block h-full">
                <Card className="h-full transition hover:-translate-y-0.5 hover:border-gold-500 space-y-3">
                  <p className="flex items-center justify-between text-sm font-semibold text-slate-600">
                    <span>Bab {c.number}</span>
                    {c.has_video && (
                      <span role="img" aria-label="Punya video">
                        ▶
                      </span>
                    )}
                  </p>
                  <h2 className="font-bold break-words text-slate-900">{c.title}</h2>
                  <p className="text-sm text-slate-600">{c.subchapter_count} subbab</p>
                  {c.locked_count > 0 && (
                    <p>
                      <Badge>
                        🔒 {c.locked_count === c.subchapter_count ? "Premium" : `${c.locked_count} subbab Premium`}
                      </Badge>
                    </p>
                  )}
                  <p>
                    <Badge tone="primary">
                      {attempted[c.id] ?? 0}/{c.subchapter_count} subbab dicoba
                    </Badge>
                  </p>
                </Card>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
