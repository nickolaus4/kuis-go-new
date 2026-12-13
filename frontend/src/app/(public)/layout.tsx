import type { ReactNode } from "react";

import { PublicHeader } from "@/components/layout/PublicHeader";

export default function PublicLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-full flex-1 flex-col">
      <PublicHeader />
      <div className="flex flex-1 flex-col">{children}</div>
      <footer className="border-t border-slate-200 bg-white">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-2 px-4 py-6 text-sm text-slate-600">
          <p>Latihan matematika untuk siswa SMP kelas 7, 8, dan 9.</p>
          <a href="/privasi" className="font-semibold text-primary-600 hover:underline">
            Kebijakan privasi
          </a>
        </div>
      </footer>
    </div>
  );
}
