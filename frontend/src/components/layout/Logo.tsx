import Link from "next/link";

import { cn } from "@/lib/cn";

const appName = process.env.NEXT_PUBLIC_APP_NAME ?? "MathSMP";

/** Logo: tanda "kotak petak" berisi simbol akar, khas buku latihan matematika. */
export function Logo({ href = "/", className }: { href?: string; className?: string }) {
  return (
    <Link
      href={href}
      className={cn("inline-flex min-h-11 items-center gap-2 font-bold text-white", className)}
    >
      <span
        aria-hidden
        className="grid size-8 place-items-center rounded-md border-2 border-gold-500 bg-white text-[0.95rem] leading-none text-primary-700"
      >
        √x
      </span>
      <span className="text-lg tracking-tight">{appName}</span>
    </Link>
  );
}
