import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";

export const metadata: Metadata = { title: "Progres" };

// Sementara. Dasbor progres dibuat di T-507.
export default function ProgressPage() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Progres</h1>
      <EmptyState
        title="Belum ada latihan"
        description="Skor dan akurasi tiap bab akan tercatat di sini setelah kamu mengerjakan latihan."
      />
    </div>
  );
}
