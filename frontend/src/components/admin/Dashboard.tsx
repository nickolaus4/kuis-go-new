"use client";

import Link from "next/link";

import { Alert, buttonClasses, Card, Spinner } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";

import { GRADES, useLoad, type Chapter } from "./shared";

export function Dashboard() {
  const { data, error } = useLoad<Chapter[]>("/admin/chapters", apiFetch);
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
        <div className="grid gap-4 sm:grid-cols-3">
          {GRADES.map((grade) => {
            const chapters = data.filter((c) => c.grade_id === grade);
            const published = chapters.filter((c) => c.is_published).length;
            const total = chapters.reduce((n, c) => n + c.question_counts.total, 0);
            const live = chapters.reduce((n, c) => n + c.question_counts.published, 0);
            return (
              <Card key={grade}>
                <h2 className="font-bold">Kelas {grade}</h2>
                <p>
                  Bab: {published} terbit, {chapters.length - published} draf
                </p>
                <p>
                  Soal: {live} terbit, {total - live} draf
                </p>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
