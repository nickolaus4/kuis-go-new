import type { ReactNode } from "react";

import { Logo } from "@/components/layout/Logo";
import { PublicHeader } from "@/components/layout/PublicHeader";

export default function PublicLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-full flex-1 flex-col">
      <PublicHeader />
      <div className="flex flex-1 flex-col">{children}</div>
      <footer className="border-t-4 border-gold-500 bg-brand-navy text-primary-100">
        <div className="mx-auto grid w-full max-w-6xl items-center gap-4 px-4 py-8 text-sm md:grid-cols-3">
          <div>
            <Logo />
          </div>
          <p>Latihan matematika untuk siswa SMP kelas 7, 8, dan 9.</p>
          <a href="/privasi" className="inline-flex min-h-11 items-center font-semibold text-white hover:underline md:justify-self-end">
            Kebijakan privasi
          </a>
        </div>
      </footer>
    </div>
  );
}
