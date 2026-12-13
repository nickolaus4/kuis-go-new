import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";

export const metadata: Metadata = { title: "Bab" };

// Sementara. Halaman lengkap dibuat di T-303.
export default function Page() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Bab</h1>
      <EmptyState
        title="Segera hadir"
        description="Kelola bab per kelas: urutan, ringkasan konsep, dan video singkat."
      />
    </div>
  );
}
