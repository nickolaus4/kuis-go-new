"use client";

import Link from "next/link";

import { Alert, buttonClasses, Card, EmptyState, Spinner } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";

import { GRADES, useLoad } from "./shared";

type Stats = {
  students_total: number;
  students_active_7d: number;
  attempts_7d: number;
  chapters: { published: number; draft: number };
  subchapters: { published: number; draft: number };
  questions: { published: number; draft: number; by_grade: Record<string, number> };
  hardest_questions: {
    question_id: string;
    excerpt: string;
    chapter_title: string;
    subchapter_title: string;
    answers: number;
    correct_rate: number;
  }[];
};

export function Dashboard() {
  const { data, error } = useLoad<Stats>("/admin/stats", apiFetch);
  const cards: [string, string | number][] = data
    ? [
        ["Total siswa", data.students_total],
        ["Siswa aktif 7 hari", data.students_active_7d],
        ["Latihan 7 hari", data.attempts_7d],
        ["Bab terbit / draf", `${data.chapters.published} / ${data.chapters.draft}`],
        ["Subbab terbit / draf", `${data.subchapters.published} / ${data.subchapters.draft}`],
        ["Soal terbit / draf", `${data.questions.published} / ${data.questions.draft}`],
        ...GRADES.map((g): [string, number] => [
          `Soal Kelas ${g}`,
          data.questions.by_grade[g] ?? 0,
        ]),
      ]
    : [];

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Dasbor</h1>
      <div className="flex flex-wrap gap-2">
        <Link href="/admin/bab/baru" className={buttonClasses()}>
          Tambah Bab
        </Link>
        <Link href="/admin/soal/baru" className={buttonClasses("secondary")}>
          Tambah Soal
        </Link>
      </div>
      {error && <Alert tone="error">{error}</Alert>}
      {!data && !error && <Spinner />}
      {data && (
        <>
          <dl className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            {cards.map(([name, value]) => (
              <Card key={name}>
                <dt className="text-sm text-slate-600">{name}</dt>
                <dd className="text-2xl font-extrabold text-primary-700">{value}</dd>
              </Card>
            ))}
          </dl>
          <section aria-labelledby="hardest" className="space-y-3">
            <h2 id="hardest" className="text-xl font-bold">
              Soal tersulit
            </h2>
            {data.hardest_questions.length === 0 && (
              <EmptyState title="Belum cukup data" description="Minimal 5 jawaban per soal." />
            )}
            <ul className="space-y-2">
              {data.hardest_questions.map((q) => (
                <li key={q.question_id}>
                  <Card>
                    <Link
                      href={`/admin/soal/${q.question_id}`}
                      className="inline-block py-2.5 font-semibold break-words text-primary-600 underline underline-offset-4"
                    >
                      {q.excerpt}
                    </Link>
                    <p className="text-sm text-slate-600">
                      {q.chapter_title} › {q.subchapter_title} · {Math.round(q.correct_rate * 100)}% benar dari {q.answers}{" "}
                      jawaban
                    </p>
                  </Card>
                </li>
              ))}
            </ul>
          </section>
        </>
      )}
    </div>
  );
}
