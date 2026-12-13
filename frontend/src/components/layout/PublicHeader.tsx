import Link from "next/link";

import { buttonClasses } from "@/components/ui";

import { Logo } from "./Logo";

/** Header halaman publik (landing, masuk, daftar, privasi). */
export function PublicHeader() {
  return (
    <header className="border-b border-slate-200 bg-white/90 backdrop-blur">
      <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-4 px-4">
        <Logo />
        <nav aria-label="Akun" className="flex items-center gap-2">
          <Link href="/masuk" className={buttonClasses("ghost", "sm")}>
            Masuk
          </Link>
          <Link href="/daftar" className={buttonClasses("primary", "sm")}>
            Daftar
          </Link>
        </nav>
      </div>
    </header>
  );
}
