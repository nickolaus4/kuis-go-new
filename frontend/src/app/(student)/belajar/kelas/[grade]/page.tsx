import type { Metadata } from "next";
import { notFound } from "next/navigation";

import { ChapterGrid, type CatalogChapter } from "@/components/catalog/ChapterGrid";
import type { Progress } from "@/lib/api/practice";
import { serverFetch } from "@/lib/api/server";
import { gradeLabel } from "@/lib/format";

export const metadata: Metadata = { title: "Daftar bab" };
export const instant = false;

export default async function GradePage({ params }: PageProps<"/belajar/kelas/[grade]">) {
  const { grade } = await params;
  if (!/^[789]$/.test(grade)) notFound();
  const [chapters, progress] = await Promise.all([
    serverFetch<CatalogChapter[]>(`/grades/${grade}/chapters`),
    serverFetch<Progress>("/me/progress"),
  ]);
  const bestScores = Object.fromEntries(progress.chapters.map((c) => [c.chapter_id, c.best_score]));

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">
        {gradeLabel(Number(grade))}
      </h1>
      <ChapterGrid key={grade} chapters={chapters} bestScores={bestScores} />
    </div>
  );
}
