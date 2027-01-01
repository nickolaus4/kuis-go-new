import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { MathContent } from "@/components/content/MathContent";
import { YouTubeEmbed } from "@/components/content/YouTubeEmbed";
import { StartPracticeForm, type PracticeSettings } from "@/components/quiz/StartPracticeForm";
import { BackLink, Badge, buttonClasses, Card } from "@/components/ui";
import { ApiError } from "@/lib/api/errors";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Subbab" };
export const instant = false;

type Link_ = { id: string; title: string };
type Subchapter = {
  chapter: Link_;
  grade_id: number;
  grade_name: string;
  title: string;
  locked: boolean;
  summary_md: string | null;
  youtube_video_id: string | null;
  question_counts: { EASY: number; MEDIUM: number; HOTS: number; total: number };
  position: number;
  total_in_chapter: number;
  prev_subchapter: Link_ | null;
  next_subchapter: Link_ | null;
  practice: PracticeSettings;
};

const navLink = "inline-flex min-h-11 items-center font-semibold break-words underline";

export default async function SubchapterPage({ params }: PageProps<"/belajar/subbab/[subchapterId]">) {
  const { subchapterId } = await params;
  const id = encodeURIComponent(subchapterId);
  const sub = await serverFetch<Subchapter>(`/subchapters/${id}`).catch((err: unknown) => {
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  });
  const active = await serverFetch<{ id: string } | null>(`/me/attempts/active?subchapter_id=${id}`);
  const { question_counts: counts, prev_subchapter: prev, next_subchapter: next } = sub;

  return (
    <div className="min-w-0 space-y-6">
      <nav aria-label="Breadcrumb" className="text-sm break-words text-slate-600">
        <Link href="/belajar" className="inline-flex min-h-11 min-w-11 items-center underline">
          Belajar
        </Link>
        {" › "}
        <Link href={`/belajar/kelas/${sub.grade_id}`} className="inline-flex min-h-11 items-center underline">
          {sub.grade_name}
        </Link>
        {" › "}
        <Link href={`/belajar/bab/${sub.chapter.id}`} className="inline-flex min-h-11 items-center underline">
          {sub.chapter.title}
        </Link>
        {" › "}
        <span aria-current="page">{sub.title}</span>
      </nav>
      <BackLink href={`/belajar/bab/${sub.chapter.id}`} label={`Kembali ke bab ${sub.chapter.title}`} />
      <p>
        <Badge>
          Subbab {sub.position} dari {sub.total_in_chapter}
        </Badge>
      </p>
      <h1 className="section-title text-3xl break-words">
        {sub.title}
      </h1>

      {sub.locked ? (
        <Card className="space-y-3">
          <h2 className="text-xl font-bold">🔒 Subbab Premium</h2>
          <p>Ringkasan, video, dan latihan subbab ini khusus pengguna Premium.</p>
          <Link href="/premium" className={buttonClasses()}>
            Buka akses Premium
          </Link>
        </Card>
      ) : (
        <section className="space-y-3">
          <h2 className="text-xl font-bold">Ringkasan Kilat</h2>
          <Card>
            <MathContent source={sub.summary_md ?? ""} variant="summary" />
          </Card>
        </section>
      )}

      {sub.youtube_video_id && (
        <section className="space-y-3">
          <h2 className="text-xl font-bold">Video Singkat</h2>
          <YouTubeEmbed
            key={sub.youtube_video_id}
            videoId={sub.youtube_video_id}
            title={sub.title}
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
        {!sub.locked ? (
          <StartPracticeForm
            key={subchapterId}
            subchapterId={subchapterId}
            total={counts.total}
            practice={sub.practice}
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

      <nav aria-label="Navigasi subbab" className="flex flex-col gap-3 sm:flex-row sm:justify-between">
        {prev && (
          <Link href={`/belajar/subbab/${prev.id}`} className={navLink}>
            ← {prev.title}
          </Link>
        )}
        {next ? (
          <Link href={`/belajar/subbab/${next.id}`} className={`${navLink} sm:ml-auto`}>
            {next.title} →
          </Link>
        ) : (
          <Link href={`/belajar/kelas/${sub.grade_id}`} className={`${buttonClasses()} sm:ml-auto`}>
            Selesai bab ✓
          </Link>
        )}
      </nav>
    </div>
  );
}
