import type { Metadata } from "next";
import Link from "next/link";
import { notFound, redirect } from "next/navigation";

import { MathContent } from "@/components/content/MathContent";
import { BackLink, Badge, buttonClasses, Card } from "@/components/ui";
import { ApiError } from "@/lib/api/errors";
import type { Progress } from "@/lib/api/practice";
import { serverFetch } from "@/lib/api/server";

export const metadata: Metadata = { title: "Bab" };
export const instant = false;

type Chapter = {
  grade_id: number;
  grade_name: string;
  title: string;
  description_md: string;
  subchapters: { id: string; title: string; has_video: boolean; locked: boolean }[];
};

const orNull = (err: unknown) => {
  if (err instanceof ApiError && err.status === 404) return null;
  throw err;
};

export default async function ChapterPage({ params }: PageProps<"/belajar/bab/[chapterId]">) {
  const { chapterId } = await params;
  const id = encodeURIComponent(chapterId);
  const chapter = await serverFetch<Chapter>(`/chapters/${id}`).catch(orNull);
  if (!chapter) {
    // Tautan lama menunjuk ke subbab.
    if (await serverFetch(`/subchapters/${id}`).catch(orNull)) redirect(`/belajar/subbab/${id}`);
    notFound();
  }
  const [siblings, progress] = await Promise.all([
    serverFetch<{ id: string }[]>(`/grades/${chapter.grade_id}/chapters`),
    serverFetch<Progress>("/me/progress"),
  ]);
  const n = siblings.findIndex((c) => c.id === chapterId) + 1;
  const best = new Map(progress.subchapters.map((s) => [s.subchapter_id, s.best_score]));
  const { subchapters } = chapter;
  const untried = subchapters.find((s) => !best.has(s.id));
  const target = untried ?? subchapters[0];
  const started = subchapters.some((s) => best.has(s.id));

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
      <BackLink href={`/belajar/kelas/${chapter.grade_id}`} label="Kembali ke daftar bab" />
      <h1 className="section-title text-3xl break-words">{chapter.title}</h1>
      {chapter.description_md && <MathContent source={chapter.description_md} variant="summary" />}
      {target && (
        <Link href={`/belajar/subbab/${target.id}`} className={buttonClasses()}>
          {started ? "Lanjutkan" : "Mulai belajar"}
        </Link>
      )}
      <ol className="space-y-2">
        {subchapters.map((s, i) => (
          <li key={s.id}>
            <Card className="flex flex-wrap items-center justify-between gap-2 p-3">
              <Link href={`/belajar/subbab/${s.id}`} className="inline-flex min-h-11 items-center font-semibold break-words underline">
                {n}.{i + 1} {s.title}
              </Link>
              <span className="flex flex-wrap gap-2">
                {s.has_video && <Badge>▶ Video</Badge>}
                {s.locked && <Badge>🔒 Premium</Badge>}
                <Badge tone={best.has(s.id) ? "success" : "primary"}>
                  {best.has(s.id) ? `Skor terbaik ${best.get(s.id)}` : "Belum dicoba"}
                </Badge>
              </span>
            </Card>
          </li>
        ))}
      </ol>
    </div>
  );
}