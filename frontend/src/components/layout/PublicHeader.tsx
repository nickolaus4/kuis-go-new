import Link from "next/link";

import { buttonClasses } from "@/components/ui";

import { Logo } from "./Logo";

/** Header halaman publik (landing, masuk, daftar, privasi). */
export function PublicHeader() {
  return (
    <header className="bg-brand-navy">
      <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-4 px-4">
        <Logo />
        <nav aria-label="Akun" className="flex items-center gap-2">
          <Link href="/masuk" className={buttonClasses("ghost", "sm", "text-white hover:bg-white/10 active:bg-white/20")}>
            Masuk
          </Link>
          <Link href="/daftar" className={buttonClasses("primary", "sm", "bg-white text-primary-700 hover:bg-primary-50 active:bg-primary-100")}>
            Daftar
          </Link>
        </nav>
      </div>
    </header>
  );
}
