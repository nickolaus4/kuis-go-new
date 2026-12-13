import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";
import { requireUser } from "@/lib/auth/session";
import { gradeLabel } from "@/lib/format";

export const metadata: Metadata = { title: "Belajar" };
export const instant = false;

// Sementara (T-105/T-106). Pemilihan kelas & bab dibuat di T-402.
export default async function LearnPage() {
  const user = await requireUser();
  const firstName = user.name.split(" ")[0];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">
          Halo, {firstName}!
        </h1>
        {user.grade_level && (
          <p className="mt-2 text-slate-700">Kamu belajar di {gradeLabel(user.grade_level)}.</p>
        )}
      </div>
      <EmptyState
        title="Bab latihan sedang disiapkan"
        description="Daftar bab dan latihan untuk kelasmu akan muncul di sini setelah guru menerbitkannya."
      />
    </div>
  );
}
