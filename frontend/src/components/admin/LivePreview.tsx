"use client";

import { useEffect, useState, type ReactNode } from "react";

import { Alert, Button } from "@/components/ui";
import { cn } from "@/lib/cn";
import { findMathErrors, type MathError } from "@/lib/math";

/** Nilai yang tertunda 250 ms agar pratinjau tidak dirender tiap ketikan. */
export function useDebounced<T>(value: T, delay = 250): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(timer);
  }, [value, delay]);
  return debounced;
}

export const mathErrorsOf = (texts: string[]): MathError[] => texts.flatMap(findMathErrors);

export function MathErrorPanel({ errors }: { errors: MathError[] }) {
  if (errors.length === 0) return null;
  return (
    <Alert tone="error" title="Rumus bermasalah (tidak bisa diterbitkan)">
      <ul className="list-disc pl-4">
        {errors.map((e, i) => (
          <li key={i} className="break-all">
            <code>{e.snippet}</code>: {e.message}
          </li>
        ))}
      </ul>
    </Alert>
  );
}

/** Desktop: form kiri, pratinjau kanan (sticky). HP: tab Edit/Pratinjau (form tetap terpasang). */
export function EditorLayout({ form, preview }: { form: ReactNode; preview: ReactNode }) {
  const [tab, setTab] = useState<"edit" | "preview">("edit");
  return (
    <div className="space-y-4">
      <div className="flex gap-2 lg:hidden">
        {(["edit", "preview"] as const).map((t) => (
          <Button
            key={t}
            variant={tab === t ? "primary" : "secondary"}
            aria-pressed={tab === t}
            onClick={() => setTab(t)}
          >
            {t === "edit" ? "Edit" : "Pratinjau"}
          </Button>
        ))}
      </div>
      <div className="grid gap-6 lg:grid-cols-2">
        <div className={cn("min-w-0", tab !== "edit" && "hidden lg:block")}>{form}</div>
        <section
          aria-label="Pratinjau"
          className={cn(
            "min-w-0 self-start rounded-card border border-slate-200 bg-card p-4 shadow-card lg:sticky lg:top-4 lg:max-h-[calc(100vh-2rem)] lg:overflow-y-auto",
            tab !== "preview" && "hidden lg:block",
          )}
        >
          {preview}
        </section>
      </div>
    </div>
  );
}
