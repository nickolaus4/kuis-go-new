import type { ReactNode } from "react";

/** Wadah form masuk/daftar di atas latar kertas berpetak. */
export function AuthCard({
  title,
  intro,
  children,
}: {
  title: string;
  intro?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-1 items-start justify-center bg-graph-paper px-4 py-10 sm:items-center">
      <div className="w-full max-w-md rounded-card border border-t-4 border-slate-200 border-t-gold-500 bg-card p-6 shadow-card sm:p-8">
        <h1 className="text-2xl font-extrabold tracking-tight text-primary-700">{title}</h1>
        {intro && <p className="mt-2 text-slate-700">{intro}</p>}
        <div className="mt-6">{children}</div>
      </div>
    </div>
  );
}
