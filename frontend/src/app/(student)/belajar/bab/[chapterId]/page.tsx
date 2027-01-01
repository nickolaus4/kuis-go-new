import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { MathContent } from "@/components/content/MathContent";
import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import { StartPracticeForm } from "@/components/quiz/StartPracticeForm";
import { Badge, buttonClasses, Card } from "@/components/ui";
import { ApiError } from "@/lib/api/errors";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Bab" };
export const instant = false;

type ChapterLink = { id: string; title: string } | null;
type Chapter = {
  grade_id: number;
  grade_name: string;
  title: string;
  locked: boolean;
  summary_md: string | null;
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
        <Link href="/belajar" className="inline-flex min-h-11 min-w-11 items-center underline">
          Belajar
        </Link>
        {" › "}
        <Link href={`/belajar/kelas/${chapter.grade_id}`} className="inline-flex min-h-11 items-center underline">
          {chapter.grade_name}
        </Link>
        {" › "}
        <span aria-current="page">{chapter.title}</span>
      </nav>
      <h1 className="section-title text-3xl break-words">
        {chapter.title}
      </h1>

      {chapter.locked ? (
        <Card className="space-y-3">
          <h2 className="text-xl font-bold">🔒 Bab Premium</h2>
          <p>Ringkasan, video, dan latihan bab ini khusus pengguna Premium.</p>
          <Link href="/premium" className={buttonClasses()}>
            Buka akses Premium
          </Link>
        </Card>
      ) : (
        <section className="space-y-3">
          <h2 className="text-xl font-bold">Ringkasan Kilat</h2>
          <Card>
            <MathContent source={chapter.summary_md ?? ""} variant="summary" />
          </Card>
        </section>
      )}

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
        {!chapter.locked ? (
          <StartPracticeForm
            key={chapterId}
            chapterId={chapterId}
            counts={counts}
            activeId={active?.id}
          />
        ) : (
          active && (
            <Link href={`/latihan/${active.id}`} className={buttonClasses("secondary")}>
              Lanjutkan latihan
            </Link>
          )
        )}
      </section>

      <nav aria-label="Navigasi bab" className="flex flex-col gap-3 sm:flex-row sm:justify-between">
        {prev && (
          <Link href={`/belajar/bab/${prev.id}`} className="inline-flex min-h-11 items-center font-semibold break-words underline">
            ← {prev.title}
          </Link>
        )}
        {next && (
          <Link
            href={`/belajar/bab/${next.id}`}
            className="inline-flex min-h-11 items-center font-semibold break-words underline sm:ml-auto"
          >
            {next.title} →
          </Link>
        )}
      </nav>
    </div>
  );
}
