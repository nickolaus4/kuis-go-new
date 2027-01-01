"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";

import {
  Alert,
  Badge,
  Button,
  buttonClasses,
  EmptyState,
  Input,
  Pagination,
  Select,
  Spinner,
} from "@/components/ui";
import { apiFetch, apiFetchPage } from "@/lib/api/client";
import { cn } from "@/lib/cn";
import { formatDateTime } from "@/lib/format";

import {
  DIFFICULTY_LABEL,
  errorMessage,
  GRADES,
  StatusBadge,
  useLoad,
  type Chapter,
  type QuestionItem,
  type Subchapter,
} from "./shared";

const cell = "block py-1 lg:table-cell lg:border-t lg:border-slate-200 lg:p-2 lg:align-top";

/** Dengan `subchapter`, tabel tertanam di halaman subbab tersebut. */
export function QuestionList({ subchapter, onChange }: { subchapter?: Subchapter; onChange?: () => void }) {
  const router = useRouter();
  const params = useSearchParams();
  const get = (key: string) => params.get(key) ?? "";
  const query = new URLSearchParams();
  for (const key of ["grade_id", "chapter_id", "subchapter_id", "difficulty", "status", "q", "page"]) {
    if (get(key)) query.set(key, get(key));
  }
  if (subchapter) {
    query.set("subchapter_id", subchapter.id);
    query.set("page_size", "100");
  }
  const path = subchapter ? `/admin/subbab/${subchapter.id}` : "/admin/soal";
  const edit = subchapter ? `?kembali=${path}` : "";
  const addHref = subchapter
    ? `/admin/soal/baru?subbab=${subchapter.id}&kembali=${path}`
    : `/admin/soal/baru?subbab=${get("subchapter_id")}`;
  const { data, error, reload } = useLoad(`/admin/questions?${query}`, apiFetchPage<QuestionItem>);
  const chapters = useLoad<Chapter[]>("/admin/chapters", apiFetch);
  const subchapters = useLoad<Subchapter[]>("/admin/subchapters", apiFetch);
  const [failure, setFailure] = useState<string>();

  /** Filter disimpan di URL; mengubah filter kembali ke halaman 1. */
  const set = (changes: Record<string, string>) => {
    const next = new URLSearchParams(query);
    next.delete("page");
    for (const [key, value] of Object.entries(changes)) {
      if (value) next.set(key, value);
      else next.delete(key);
    }
    router.replace(`${path}?${next}`, { scroll: false });
  };

  async function act(path: string, method: "POST" | "PATCH" | "DELETE", body?: unknown) {
    setFailure(undefined);
    try {
      await apiFetch(path, { method, body });
      reload();
      onChange?.();
    } catch (err) {
      setFailure(errorMessage(err));
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        {subchapter ? (
          <h2 className="text-xl font-bold">Soal di subbab ini</h2>
        ) : (
          <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Soal</h1>
        )}
        <Link href={addHref} className={buttonClasses()}>
          {subchapter ? "Tambah soal" : "Tambah Soal"}
        </Link>
      </div>
      {subchapter && (
        <p className="text-sm text-slate-600">
          Terbit: Mudah {subchapter.question_counts.by_difficulty.EASY} · Sedang {subchapter.question_counts.by_difficulty.MEDIUM} · HOTS{" "}
          {subchapter.question_counts.by_difficulty.HOTS}
        </p>
      )}
      <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        {!subchapter && (
          <>
        <Select
          aria-label="Kelas"
          value={get("grade_id")}
          onChange={(e) => set({ grade_id: e.target.value, chapter_id: "", subchapter_id: "" })}
        >
          <option value="">Semua kelas</option>
          {GRADES.map((g) => (
            <option key={g} value={g}>
              Kelas {g}
            </option>
          ))}
        </Select>
        <Select
          key={chapters.data ? "ready" : "loading"}
          aria-label="Bab"
          value={get("chapter_id")}
          onChange={(e) => set({ chapter_id: e.target.value, subchapter_id: "" })}
        >
          <option value="">Semua bab</option>
          {chapters.data
            ?.filter((c) => !get("grade_id") || String(c.grade_id) === get("grade_id"))
            .map((c) => (
              <option key={c.id} value={c.id}>
                {c.title}
              </option>
            ))}
        </Select>
        <Select
          key={subchapters.data ? "s-ready" : "s-loading"}
          aria-label="Subbab"
          value={get("subchapter_id")}
          onChange={(e) => set({ subchapter_id: e.target.value })}
        >
          <option value="">Semua subbab</option>
          {subchapters.data
            ?.filter((s) => (!get("grade_id") || String(s.grade_id) === get("grade_id")) && (!get("chapter_id") || s.chapter_id === get("chapter_id")))
            .map((s) => (
              <option key={s.id} value={s.id}>
                {s.title}
              </option>
            ))}
        </Select>
        <Select
          aria-label="Tingkat"
          value={get("difficulty")}
          onChange={(e) => set({ difficulty: e.target.value })}
        >
          <option value="">Semua tingkat</option>
          {Object.entries(DIFFICULTY_LABEL).map(([value, label]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </Select>
          </>
        )}
        <Select
          aria-label="Status"
          value={get("status")}
          onChange={(e) => set({ status: e.target.value })}
        >
          <option value="">Aktif</option>
          <option value="published">Terbit</option>
          <option value="draft">Draf</option>
          <option value="archived">Diarsipkan</option>
        </Select>
        {!subchapter && <Input
          aria-label="Cari soal"
          placeholder="Cari teks soal"
          defaultValue={get("q")}
          // ponytail: satu request per ketikan (sama dengan cari bab); debounce bila soal sudah banyak.
          onChange={(e) => set({ q: e.target.value })}
        />}
      </div>
      {(failure || error) && <Alert tone="error">{failure || error}</Alert>}
      {!data && !error && <Spinner />}
      {data?.data.length === 0 && <EmptyState title={subchapter ? "Belum ada soal" : "Tidak ada soal"} />}
      {data && data.data.length > 0 && (
        <table className="block w-full text-sm lg:table lg:border-separate lg:border-spacing-0 lg:overflow-hidden lg:rounded-card lg:border lg:border-slate-200 lg:bg-card lg:shadow-card">
          <thead className="hidden bg-primary-50 text-left text-primary-800 lg:table-header-group">
            <tr>
              {[subchapter ? "No" : "Bab", "Soal", "Tingkat", "Gambar", "Status", "Diperbarui", "Aksi"].map((h) => (
                <th key={h} className="p-2">
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="block space-y-2 lg:table-row-group">
            {data.data.map((q, i) => (
              <tr
                key={q.id}
                className="block rounded-card border border-slate-200 bg-card p-3 shadow-card lg:table-row lg:rounded-none lg:p-0 lg:shadow-none lg:hover:bg-primary-50/50"
              >
                <td className={cell}>
                  {subchapter
                    ? (data.meta.page - 1) * data.meta.page_size + i + 1
                    : `Kelas ${q.grade_id} · ${q.chapter_title} › ${q.subchapter_title}`}
                </td>
                <td className={cn(cell, "font-semibold break-words")}>{q.question_excerpt}</td>
                <td className={cell}>
                  <Badge tone="primary">{DIFFICULTY_LABEL[q.difficulty]}</Badge>
                </td>
                <td className={cell}>
                  {q.has_image && (
                    <span role="img" aria-label="Ada gambar">
                      🖼️
                    </span>
                  )}
                </td>
                <td className={cell}>
                  <StatusBadge item={q} />
                </td>
                <td className={cell}>{formatDateTime(q.updated_at)}</td>
                <td className={cell}>
                  <div className="flex flex-wrap gap-2 xl:flex-nowrap xl:whitespace-nowrap">
                    {q.archived_at ? (
                      <Button onClick={() => act(`/admin/questions/${q.id}/restore`, "POST")}>
                        Pulihkan
                      </Button>
                    ) : (
                      <>
                        <Link href={`/admin/soal/${q.id}${edit}`} className={buttonClasses("secondary")}>
                          Edit
                        </Link>
                        <Button
                          variant="secondary"
                          onClick={() =>
                            act(`/admin/questions/${q.id}/publish`, "PATCH", {
                              is_published: !q.is_published,
                            })
                          }
                        >
                          {q.is_published ? "Batalkan terbit" : "Terbitkan"}
                        </Button>
                        <Button
                          variant="ghost"
                          onClick={() => act(`/admin/questions/${q.id}`, "DELETE")}
                        >
                          Arsipkan
                        </Button>
                      </>
                    )}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {data && (
        <Pagination
          page={data.meta.page}
          pageSize={data.meta.page_size}
          total={data.meta.total}
          onPageChange={(p) => set({ page: String(p) })}
        />
      )}
    </div>
  );
}
