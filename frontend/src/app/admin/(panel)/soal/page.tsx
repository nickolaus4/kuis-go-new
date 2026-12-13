import type { Metadata } from "next";

import { EmptyState } from "@/components/ui";

export const metadata: Metadata = { title: "Bank soal" };

// Sementara. Halaman lengkap dibuat di T-304.
export default function Page() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Bank soal</h1>
      <EmptyState
        title="Segera hadir"
        description="Tambah dan ubah soal, opsi jawaban, gambar, serta pembahasan."
      />
    </div>
  );
}
