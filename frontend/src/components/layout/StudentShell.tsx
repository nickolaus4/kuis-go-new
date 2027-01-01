"use client";

import { useState, type ReactNode } from "react";

import { Badge } from "@/components/ui";
import { STUDENT_LOGIN } from "@/lib/auth/navigation";
import type { User } from "@/lib/auth/types";
import { cn } from "@/lib/cn";
import { gradeLabel } from "@/lib/format";

import { Logo } from "./Logo";
import { LogoutButton } from "./LogoutButton";
import { NavLink } from "./NavLink";

const NAV = [
  { href: "/belajar", label: "Belajar" },
  { href: "/progres", label: "Progres" },
  { href: "/akun", label: "Akun" },
];

const linkBase =
  "flex min-h-11 items-center rounded-md px-3 text-[0.95rem] font-bold text-primary-100 hover:bg-white/10 hover:text-white";
const linkActive = "bg-white/10 text-white shadow-[inset_0_-3px_0_var(--color-gold-500)]";

/** Kerangka halaman siswa: header dengan navigasi, nama, kelas, dan tombol keluar. */
export function StudentShell({ user, children }: { user: User; children: ReactNode }) {
  const [open, setOpen] = useState(false);

  return (
    <div className="flex min-h-full flex-1 flex-col">
      <header className="border-b-4 border-gold-500 bg-brand-navy">
        <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-4 px-4">
          <div className="flex items-center gap-6">
            <Logo href="/belajar" />
            <nav aria-label="Navigasi utama" className="hidden items-center gap-1 md:flex">
              {NAV.map((item) => (
                <NavLink
                  key={item.href}
                  href={item.href}
                  className={linkBase}
                  activeClassName={linkActive}
                >
                  {item.label}
                </NavLink>
              ))}
            </nav>
          </div>

          <div className="hidden items-center gap-3 md:flex" data-testid="user-menu">
            <span className="text-sm font-semibold text-white">{user.name}</span>
            {user.grade_level && <Badge tone="primary">{gradeLabel(user.grade_level)}</Badge>}
            {user.premium?.active && <Badge tone="success">Premium</Badge>}
            <LogoutButton redirectTo={STUDENT_LOGIN} className="text-white hover:bg-white/10 active:bg-white/20" />
          </div>

          <button
            type="button"
            className="inline-flex min-h-11 items-center rounded-md px-3 text-sm font-semibold text-white hover:bg-white/10 md:hidden"
            aria-expanded={open}
            aria-controls="student-mobile-menu"
            onClick={() => setOpen((v) => !v)}
          >
            {open ? "Tutup" : "Menu"}
          </button>
        </div>

        <div
          id="student-mobile-menu"
          className={cn("border-t border-white/15 px-4 py-3 md:hidden", !open && "hidden")}
        >
          <p className="flex items-center gap-2 pb-3 text-sm font-semibold text-white">
            {user.name}
            {user.grade_level && <Badge tone="primary">{gradeLabel(user.grade_level)}</Badge>}
            {user.premium?.active && <Badge tone="success">Premium</Badge>}
          </p>
          <nav aria-label="Navigasi utama (seluler)" className="flex flex-col gap-1">
            {NAV.map((item) => (
              <NavLink
                key={item.href}
                href={item.href}
                className={linkBase}
                activeClassName={linkActive}
                onNavigate={() => setOpen(false)}
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
          <div className="pt-2">
            <LogoutButton redirectTo={STUDENT_LOGIN} className="w-full justify-start px-3 text-white hover:bg-white/10 active:bg-white/20" />
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">{children}</main>
    </div>
  );
}
