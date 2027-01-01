"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { cn } from "@/lib/cn";

/** Tautan navigasi yang ditandai aktif (aria-current) saat path cocok. */
export function NavLink({
  href,
  exact = false,
  also = [],
  children,
  className,
  activeClassName,
  onNavigate,
}: {
  href: string;
  exact?: boolean;
  /** Prefix path lain yang juga dianggap aktif. */
  also?: string[];
  children: ReactNode;
  className?: string;
  activeClassName?: string;
  onNavigate?: () => void;
}) {
  const pathname = usePathname();
  const under = (base: string) => pathname === base || pathname.startsWith(`${base}/`);
  const active = exact ? pathname === href : [href, ...also].some(under);
  return (
    <Link
      href={href}
      aria-current={active ? "page" : undefined}
      onClick={onNavigate}
      className={cn(className, active && activeClassName)}
    >
      {children}
    </Link>
  );
}
