"use client";

import { useRouter } from "next/navigation";
import { Fragment, useCallback, useEffect, useState, type ReactNode } from "react";

import { Badge } from "@/components/ui";
import { ApiError, friendlyMessage } from "@/lib/api/errors";

export type Difficulty = "EASY" | "MEDIUM" | "HOTS";

export const DIFFICULTY_LABEL: Record<Difficulty, string> = {
  EASY: "Mudah",
  MEDIUM: "Sedang",
  HOTS: "HOTS",
};

export const GRADES = [7, 8, 9] as const;

/** Hanya path internal admin; mencegah open redirect. */
export const safeBack = (v: string | null) => (v?.startsWith("/admin/") ? v : undefined);

export type Chapter = {
  id: string;
  grade_id: number;
  title: string;
  description_md: string;
  is_published: boolean;
  archived_at: string | null;
  subchapter_counts: { total: number; published: number };
};

export type Subchapter = {
  id: string;
  chapter_id: string;
  chapter_title: string;
  grade_id: number;
  title: string;
  summary_md: string;
  youtube_video_id: string | null;
  is_premium: boolean;
  practice_time_limit_minutes: number;
  reveal_answers: boolean;
  is_published: boolean;
  archived_at: string | null;
  question_counts: {
    total: number;
    published: number;
    by_difficulty: Record<Difficulty, number>;
  };
};

export type QuestionItem = {
  id: string;
  chapter_title: string;
  subchapter_title: string;
  grade_id: number;
  difficulty: Difficulty;
  question_excerpt: string;
  has_image: boolean;
  is_published: boolean;
  archived_at: string | null;
  updated_at: string;
};

export type Question = {
  id: string;
  subchapter_id: string;
  difficulty: Difficulty;
  question_md: string;
  image: { id: string; url: string } | null;
  explanation_md: string;
  explanation_youtube_id: string | null;
  options: { id: string; content_md: string; is_correct: boolean }[];
  is_published: boolean;
  archived_at: string | null;
};

export function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : friendlyMessage("INTERNAL_ERROR");
}

export function StatusBadge({
  item,
}: {
  item: { is_published: boolean; archived_at: string | null };
}) {
  if (item.archived_at) return <Badge tone="danger">Diarsipkan</Badge>;
  return item.is_published ? (
    <Badge tone="success">Terbit</Badge>
  ) : (
    <Badge tone="warning">Draf</Badge>
  );
}

/** Memuat data saat path berubah; `load` harus fungsi level modul (apiFetch/apiFetchPage). */
export function useLoad<T>(path: string, load: (path: string) => Promise<T>) {
  const [state, setState] = useState<{ path?: string; data?: T; error?: string }>({});
  const [version, setVersion] = useState(0);

  useEffect(() => {
    let active = true;
    load(path).then(
      (data) => active && setState({ path, data }),
      (err) => active && setState({ path, error: errorMessage(err) }),
    );
    return () => {
      active = false;
    };
  }, [path, load, version]);

  const reload = useCallback(() => setVersion((v) => v + 1), []);
  const current = state.path === path;
  return {
    data: current ? state.data : undefined,
    error: current ? state.error : undefined,
    reload,
  };
}

/** Peringatan browser saat ada perubahan belum disimpan. */
export function useUnsavedWarning(dirty: boolean) {
  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);
}

/**
 * Cache Components menyimpan state halaman antar navigasi (Activity);
 * form harus kosong lagi setiap dibuka lewat tautan.
 */
export function Fresh({ children }: { children: ReactNode }) {
  const { bfcacheId } = useRouter();
  return <Fragment key={bfcacheId}>{children}</Fragment>;
}
