import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { MathContent } from "@/components/content/MathContent";
import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import { StartPracticeForm } from "@/components/quiz/StartPracticeForm";
import { Badge, Card } from "@/components/ui";
import { ApiError } from "@/lib/api/errors";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Bab" };
export const instant = false;

type ChapterLink = { id: string; title: string } | null;
type Chapter = {
  grade_id: number;
  grade_name: string;
  title: string;
  summary_md: string;
  youtube_video_id: string | null;
  question_counts: { EASY: number; MEDIUM: number; HOTS: number; total: number };
  prev_chapter: ChapterLink;
  next_chapter: ChapterLink;
};

export default async function ChapterPage({ params }: PageProps<"/belajar/bab/[chapterId]">) {
  const { chapterId } = await params;
  const chapter = await serverFetch<Chapter>(`/chapters/${encodeURIComponent(chapterId)}`).catch(
    (err: unknown) => {
      if (err instanceof ApiError && err.status === 404) notFound();
      throw err;
    },
  );
  const active = await serverFetch<{ id: string } | null>(
    `/me/attempts/active?chapter_id=${encodeURIComponent(chapterId)}`,
  );
  const { question_counts: counts, prev_chapter: prev, next_chapter: next } = chapter;

  return (
    <div className="min-w-0 space-y-6">
      <nav aria-label="Breadcrumb" className="text-sm break-words text-slate-600">
        <Link href="/belajar" className="underline">
          Belajar
        </Link>
        {" › "}
        <Link href={`/belajar/kelas/${chapter.grade_id}`} className="underline">
          {chapter.grade_name}
        </Link>
        {" › "}
        <span aria-current="page">{chapter.title}</span>
      </nav>
      <h1 className="text-3xl font-extrabold tracking-tight break-words text-primary-700">
        {chapter.title}
      </h1>

      <section className="space-y-3">
        <h2 className="text-xl font-bold">Ringkasan Kilat</h2>
        <Card>
          <MathContent source={chapter.summary_md} variant="summary" />
        </Card>
      </section>

      {chapter.youtube_video_id && (
        <section className="space-y-3">
          <h2 className="text-xl font-bold">Video Singkat</h2>
          <YouTubeEmbed
            key={chapter.youtube_video_id}
            videoId={chapter.youtube_video_id}
            title={chapter.title}
          />
        </section>
      )}

      <section className="space-y-3">
        <h2 className="text-xl font-bold">Latihan Soal</h2>
        <p>
          <Badge tone="primary">
            Mudah {counts.EASY} · Sedang {counts.MEDIUM} · HOTS {counts.HOTS}
          </Badge>
        </p>
        <StartPracticeForm
          key={chapterId}
          chapterId={chapterId}
          counts={counts}
          activeId={active?.id}
        />
      </section>

      <nav aria-label="Navigasi bab" className="flex flex-col gap-3 sm:flex-row sm:justify-between">
        {prev && (
          <Link href={`/belajar/bab/${prev.id}`} className="font-semibold break-words underline">
            ← {prev.title}
          </Link>
        )}
        {next && (
          <Link
            href={`/belajar/bab/${next.id}`}
            className="font-semibold break-words underline sm:ml-auto"
          >
            {next.title} →
          </Link>
        )}
      </nav>
    </div>
  );
}
