import type { Metadata } from "next";

import Link from "next/link";

import { Badge, Card } from "@/components/ui";
import { serverFetch } from "@/lib/api/server";
import { requireUser } from "@/lib/auth/session";
import { gradeLabel } from "@/lib/format";

export const metadata: Metadata = { title: "Belajar" };
export const instant = false;

type Grade = { id: number; name: string; chapter_count: number };

export default async function LearnPage() {
  const user = await requireUser();
  const firstName = user.name.split(" ")[0];
  const mine = (g: Grade) => g.id === user.grade_level;
  const grades = (await serverFetch<Grade[]>("/grades")).sort(
    (a, b) => Number(mine(b)) - Number(mine(a)),
  );

  return (
    <div className="space-y-8">
      <div className="text-center">
        <h1 className="section-title text-3xl">
          Halo, {firstName}!
        </h1>
        {user.grade_level && (
          <p className="mt-3 text-slate-700">Kamu belajar di {gradeLabel(user.grade_level)}.</p>
        )}
      </div>
      <ul className="grid gap-4 md:grid-cols-3">
        {grades.map((g) => (
          <li key={g.id}>
            <Link href={`/belajar/kelas/${g.id}`} className="block h-full">
              <Card className="h-full transition hover:-translate-y-0.5 hover:border-gold-500 space-y-2 border-t-4 border-t-gold-500">
                <h2 className="flex items-center justify-between gap-2 text-xl font-bold text-slate-900">
                  {gradeLabel(g.id)}
                  {mine(g) && <Badge tone="marker">Kelasmu</Badge>}
                </h2>
                <p className="text-sm text-slate-600">{g.chapter_count} bab</p>
              </Card>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
