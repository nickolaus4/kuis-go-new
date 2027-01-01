"use client";

import { useEffect, useState, type ReactNode } from "react";

import { Badge } from "@/components/ui";
import { STUDENT_LOGIN } from "@/lib/auth/navigation";
import type { User } from "@/lib/auth/types";
import { cn } from "@/lib/cn";
import { gradeLabel } from "@/lib/format";

import { Logo } from "./Logo";
import { LogoutButton } from "./LogoutButton";
import { NavLink } from "./NavLink";

const NAV = [
  { href: "/belajar", label: "Belajar", also: ["/latihan"], icon: "M4 5h7v14H4zM13 5h7v14h-7z" },
  { href: "/progres", label: "Progres", icon: "M5 20v-6M12 20V4M19 20v-10" },
  { href: "/akun", label: "Akun", icon: "M12 12a4 4 0 100-8 4 4 0 000 8zM5 20c1-4 4-5 7-5s6 1 7 5" },
];

const linkBase =
  "flex min-h-11 items-center gap-3 rounded-md px-3 text-[0.95rem] font-bold text-primary-100 hover:bg-white/10 hover:text-white";
const linkActive = "bg-white/15 text-white shadow-[inset_4px_0_0_var(--color-gold-500)]";

/** Kerangka halaman siswa: sidebar di desktop, laci menu di HP. */
export function StudentShell({ user, children }: { user: User; children: ReactNode }) {
  const [open, setOpen] = useState(false);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open]);

  const nav = (
    <nav aria-label="Navigasi utama" className="flex flex-col gap-1">
      {NAV.map((item) => (
        <NavLink
          key={item.href}
          href={item.href}
          also={item.also}
          className={linkBase}
          activeClassName={linkActive}
          onNavigate={() => setOpen(false)}
        >
          <svg aria-hidden="true" viewBox="0 0 24 24" className="size-5" fill="none" stroke="currentColor" strokeWidth="2">
            <path d={item.icon} />
          </svg>
          {item.label}
        </NavLink>
      ))}
    </nav>
  );

  const account = (testId?: string) => (
    <div className="flex flex-col items-start gap-2 px-3" data-testid={testId}>
      <span className="text-sm font-semibold break-words text-white">{user.name}</span>
      {user.grade_level && <Badge tone="primary">{gradeLabel(user.grade_level)}</Badge>}
      {user.premium?.active && <Badge tone="success">Premium</Badge>}
      <LogoutButton redirectTo={STUDENT_LOGIN} className="text-white hover:bg-white/10 active:bg-white/20" />
    </div>
  );

  return (
    <div className="flex min-h-full flex-1">
      <aside
        aria-label="Sidebar siswa"
        className="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col overflow-y-auto bg-brand-navy p-4 lg:flex"
      >
        <Logo href="/belajar" className="mb-6 px-1" />
        {nav}
        <div className="mt-auto pt-6">{account("user-menu")}</div>
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-16 items-center gap-2 border-b-4 border-gold-500 bg-brand-navy px-4 lg:hidden">
          <button
            type="button"
            className="inline-flex min-h-11 items-center rounded-md px-3 text-sm font-semibold text-white hover:bg-white/10"
            aria-expanded={open}
            aria-controls="student-drawer"
            onClick={() => setOpen((v) => !v)}
          >
            {open ? "Tutup" : "Menu"}
          </button>
          <Logo href="/belajar" />
        </header>

        <div id="student-drawer" className={cn("space-y-3 bg-brand-navy p-4 lg:hidden", !open && "hidden")}>
          {open && (
            <>
              {nav}
              {account()}
            </>
          )}
        </div>

        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8">{children}</main>
      </div>
    </div>
  );
}
