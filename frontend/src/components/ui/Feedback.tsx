import type { HTMLAttributes, ReactNode } from "react";

import { cn } from "@/lib/cn";

// ------------------------------------------------------------------ Alert --

type Tone = "info" | "success" | "warning" | "error";

const alertTones: Record<Tone, string> = {
  info: "border-primary-200 bg-primary-50 text-primary-800",
  success: "border-success/30 bg-success-50 text-success",
  warning: "border-warning/30 bg-warning-50 text-warning",
  error: "border-danger/30 bg-danger-50 text-danger",
};

/** Pesan di dalam halaman. Tone "error" diumumkan segera ke pembaca layar (role=alert). */
export function Alert({
  tone = "info",
  title,
  children,
  className,
}: {
  tone?: Tone;
  title?: ReactNode;
  children?: ReactNode;
  className?: string;
}) {
  return (
    <div
      role={tone === "error" ? "alert" : "status"}
      className={cn("rounded-lg border px-4 py-3 text-sm", alertTones[tone], className)}
    >
      {title && <p className="font-semibold">{title}</p>}
      {children && <div className={cn(title && "mt-1")}>{children}</div>}
    </div>
  );
}

// ------------------------------------------------------------------ Badge --

const badgeTones = {
  neutral: "bg-slate-100 text-slate-700",
  primary: "bg-primary-100 text-primary-700",
  success: "bg-success-50 text-success",
  warning: "bg-warning-50 text-warning",
  danger: "bg-danger-50 text-danger",
  marker: "bg-marker text-primary-800",
};

export function Badge({
  tone = "neutral",
  children,
  className,
}: {
  tone?: keyof typeof badgeTones;
  children: ReactNode;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-md px-2 py-0.5 text-xs font-semibold whitespace-nowrap",
        badgeTones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}

// ------------------------------------------------------------------- Card --

export function Card({ className, ...rest }: HTMLAttributes<HTMLDivElement>) {
  return (
    <div className={cn("rounded-card border border-slate-200 bg-card p-5 shadow-card", className)} {...rest} />
  );
}

// --------------------------------------------------------------- Skeleton --

export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden className={cn("animate-pulse rounded-md bg-slate-200", className)} />;
}

// ------------------------------------------------------------- EmptyState --

/** Keadaan kosong: jelaskan apa yang bisa dilakukan, bukan sekadar "tidak ada data". */
export function EmptyState({
  title,
  description,
  action,
  className,
}: {
  title: ReactNode;
  description?: ReactNode;
  action?: ReactNode;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "rounded-card border border-dashed border-slate-300 bg-card px-6 py-10 text-center",
        className,
      )}
    >
      <p className="font-semibold text-slate-900">{title}</p>
      {description && <p className="mx-auto mt-1 max-w-md text-sm text-slate-600">{description}</p>}
      {action && <div className="mt-4 flex justify-center">{action}</div>}
    </div>
  );
}
