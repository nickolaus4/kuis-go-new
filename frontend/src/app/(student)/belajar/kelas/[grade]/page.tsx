import type { Metadata } from "next";
import { notFound } from "next/navigation";

import { BackLink } from "@/components/ui";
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
  const attempted: Record<string, number> = {};
  for (const s of progress.subchapters) attempted[s.chapter_id] = (attempted[s.chapter_id] ?? 0) + 1;

  return (
    <div className="space-y-6">
      <BackLink href="/belajar" label="Kembali ke daftar kelas" />
      <h1 className="section-title text-3xl">
        {gradeLabel(Number(grade))}
      </h1>
      <ChapterGrid key={grade} chapters={chapters} attempted={attempted} />
    </div>
  );
}
