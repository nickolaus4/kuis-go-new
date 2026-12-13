"use client";

import { useState, type ReactNode } from "react";

import { ADMIN_LOGIN } from "@/lib/auth/navigation";
import type { User } from "@/lib/auth/types";
import { cn } from "@/lib/cn";

import { Logo } from "./Logo";
import { LogoutButton } from "./LogoutButton";
import { NavLink } from "./NavLink";

const NAV = [
  { href: "/admin", label: "Dasbor", exact: true },
  { href: "/admin/bab", label: "Bab" },
  { href: "/admin/soal", label: "Soal" },
  { href: "/admin/siswa", label: "Siswa" },
];

const linkBase =
  "flex min-h-11 items-center rounded-md px-3 text-[0.95rem] font-semibold text-slate-700 hover:bg-primary-50 hover:text-primary-700";
const linkActive = "bg-primary-600 text-white hover:bg-primary-600 hover:text-white";

/** Kerangka panel admin: sidebar di desktop, laci menu di HP. */
export function AdminShell({ user, children }: { user: User; children: ReactNode }) {
  const [open, setOpen] = useState(false);

  const nav = (
    <nav aria-label="Navigasi admin" className="flex flex-col gap-1">
      {NAV.map((item) => (
        <NavLink
          key={item.href}
          href={item.href}
          exact={item.exact}
          className={linkBase}
          activeClassName={linkActive}
          onNavigate={() => setOpen(false)}
        >
          {item.label}
        </NavLink>
      ))}
    </nav>
  );

  return (
    <div className="flex min-h-full flex-1">
      <aside className="hidden w-60 shrink-0 flex-col border-r border-slate-200 bg-white p-4 lg:flex">
        <Logo href="/admin" className="mb-6 px-1" />
        {nav}
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex h-16 items-center justify-between gap-3 border-b border-slate-200 bg-white px-4">
          <div className="flex items-center gap-2 lg:hidden">
            <button
              type="button"
              className="inline-flex min-h-11 items-center rounded-md px-3 text-sm font-semibold text-primary-600 hover:bg-primary-50"
              aria-expanded={open}
              aria-controls="admin-drawer"
              onClick={() => setOpen((v) => !v)}
            >
              {open ? "Tutup" : "Menu"}
            </button>
            <Logo href="/admin" />
          </div>
          <p className="hidden text-sm text-slate-600 lg:block">Panel admin</p>
          <div className="flex items-center gap-3" data-testid="user-menu">
            <span className="text-sm font-semibold text-slate-800">{user.name}</span>
            <LogoutButton redirectTo={ADMIN_LOGIN} />
          </div>
        </header>

        <div
          id="admin-drawer"
          className={cn("border-b border-slate-200 bg-white p-4 lg:hidden", !open && "hidden")}
        >
          {nav}
        </div>

        <main className="w-full flex-1 px-4 py-8 lg:px-8">{children}</main>
      </div>
    </div>
  );
}
