import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";

export const metadata: Metadata = { title: "Dasbor admin" };

// Sementara. Ringkasan konten dibuat di T-303, statistik lengkap di T-602.
export default function AdminDashboardPage() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Dasbor</h1>
      <EmptyState
        title="Belum ada konten"
        description="Ringkasan jumlah bab dan soal per kelas akan tampil di sini setelah fitur bab & bank soal tersedia."
      />
    </div>
  );
}
