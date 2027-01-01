import type { Metadata } from "next";
import Link from "next/link";

import { ChapterProgressList } from "@/components/progress/ChapterProgressList";
import { buttonClasses, Card, EmptyState } from "@/components/ui";
import type { HistoryItem, Progress } from "@/lib/api/practice";
import { serverFetch } from "@/lib/api/server";
import { requireUser } from "@/lib/auth/session";
import { formatDateTime } from "@/lib/format";

export const metadata: Metadata = { title: "Progres" };
export const instant = false;

export default async function ProgressPage() {
  const [user, { summary, subchapters, needs_review, not_started }, history] = await Promise.all([
    requireUser(),
    serverFetch<Progress>("/me/progress"),
    // ponytail: 20 terbaru (satu halaman default); tambah Pagination bila siswa butuh lebih.
    serverFetch<HistoryItem[]>("/me/attempts"),
  ]);
  const stats: [string, number | string][] = [
    ["Bab dicoba", summary.chapters_attempted],
    ["Total latihan", summary.total_attempts],
    ["Rata-rata skor terbaik", summary.avg_best_score.toLocaleString("id-ID")],
    ["Akurasi keseluruhan", `${summary.overall_accuracy_pct.toLocaleString("id-ID")}%`],
  ];

  return (
    <div className="min-w-0 space-y-6">
      <h1 className="section-title text-3xl">Progres</h1>
      {subchapters.length === 0 ? (
        <EmptyState
          title="Belum ada latihan"
          description={`Mulai dari subbab pertama${user.grade_level ? ` Kelas ${user.grade_level}` : ""}.`}
          action={
            <Link
              href={not_started[0] ? `/belajar/subbab/${not_started[0].subchapter_id}` : "/belajar"}
              className={buttonClasses()}
            >
              Mulai belajar
            </Link>
          }
        />
      ) : (
        <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
          {stats.map(([name, value]) => (
            <Card key={name} className="flex flex-col-reverse justify-end gap-1 text-center">
              <dt className="text-sm text-slate-600">{name}</dt>
              <dd className="text-4xl font-extrabold tracking-tight break-words text-primary-700">{value}</dd>
            </Card>
          ))}
        </dl>
      )}
      {needs_review.length > 0 && (
        <section aria-labelledby="needs-review" className="space-y-3">
          <h2 id="needs-review" className="text-xl font-bold">
            Perlu diulang
          </h2>
          <ul className="space-y-2">
            {needs_review.map((c) => (
              <li key={c.subchapter_id} className="flex flex-wrap items-center justify-between gap-2 rounded-card border border-slate-200 bg-card p-3 shadow-card">
                <span className="min-w-0 break-words">
                  {c.chapter_title} › {c.subchapter_title} (skor terakhir {c.last_score})
                </span>
                <Link
                  href={c.can_retry ? `/belajar/subbab/${c.subchapter_id}` : `/latihan/${c.last_attempt_id}/hasil`}
                  className={buttonClasses("secondary")}
                >
                  {c.can_retry ? "Latihan lagi" : "Lihat pembahasan"}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      {not_started.length > 0 && (
        <section aria-labelledby="not-started" className="space-y-3">
          <h2 id="not-started" className="text-xl font-bold">
            Belum dicoba
          </h2>
          <ul className="list-disc pl-5">
            {not_started.map((c) => (
              <li key={c.subchapter_id}>
                <Link href={`/belajar/subbab/${c.subchapter_id}`} className="inline-block py-2.5 break-words underline">
                  {c.chapter_title} › {c.title}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      {subchapters.length > 0 && <ChapterProgressList chapters={subchapters} />}
      {history.length > 0 && (
        <section aria-labelledby="history" className="space-y-3">
          <h2 id="history" className="text-xl font-bold">
            Riwayat terbaru
          </h2>
          <ul className="space-y-2">
            {history.map((a) => (
              <li key={a.id}>
                <Link href={`/latihan/${a.id}/hasil`} className="inline-block py-2.5 break-words underline">
                  {a.chapter_title} › {a.subchapter_title} · skor {a.score} ({a.correct_count}/{a.total_questions}) ·{" "}
                  {formatDateTime(a.completed_at)}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </div>
  );
}
