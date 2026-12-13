import { Suspense } from "react";

import { SystemStatus, SystemStatusSkeleton } from "@/components/SystemStatus";

const appName = process.env.NEXT_PUBLIC_APP_NAME ?? "MathSMP";

// Halaman awal sementara (tahap setup). Landing page sebenarnya dibuat di T-104.
export default function HomePage() {
  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col justify-center gap-6 px-4 py-12">
      <header className="space-y-3">
        <p className="text-sm font-semibold tracking-wide text-primary-600 uppercase">{appName}</p>
        <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">Latihan Matematika SMP</h1>
        <p className="text-slate-600">
          Latihan soal bertahap untuk kelas 7, 8, dan 9 — lengkap dengan pembahasan langkah demi
          langkah dan video singkat.
        </p>
      </header>

      <Suspense fallback={<SystemStatusSkeleton />}>
        <SystemStatus />
      </Suspense>

      <p className="text-xs text-slate-500">
        Halaman ini adalah penanda tahap setup (Fase 0). Fitur aplikasi dibangun mengikuti{" "}
        <code>docs/PLAN.md</code>.
      </p>
    </main>
  );
}
