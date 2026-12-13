import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";

export const metadata: Metadata = { title: "Siswa" };

// Sementara. Halaman lengkap dibuat di T-602.
export default function Page() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Siswa</h1>
      <EmptyState
        title="Segera hadir"
        description="Lihat daftar siswa, progres, dan kelola akun."
      />
    </div>
  );
}
