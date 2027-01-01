"use client";

import Link from "next/link";
import { useState } from "react";

import { Alert, Badge, Button, buttonClasses, ConfirmDialog, EmptyState, Input, Select, Spinner, useToast } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";

import { ChapterRow } from "./ChapterRow";
import { errorMessage, useLoad, type Chapter, type Subchapter } from "./shared";

export function SubchapterList({ chapter }: { chapter: Chapter }) {
  const toast = useToast();
  const [status, setStatus] = useState("active");
  const [search, setSearch] = useState("");
  const [order, setOrder] = useState<Subchapter[] | null>(null);
  const [archiving, setArchiving] = useState<Subchapter | null>(null);
  const [failure, setFailure] = useState<string>();
  const archived = status === "archived";
  const { data, error, reload } = useLoad<Subchapter[]>(
    `/admin/subchapters?chapter_id=${chapter.id}&status=${archived ? "archived" : "active"}`,
    apiFetch,
  );
  const chapters = useLoad<Chapter[]>(`/admin/chapters?grade_id=${chapter.grade_id}&status=active`, apiFetch);
  const n = (chapters.data?.findIndex((c) => c.id === chapter.id) ?? -1) + 1;

  const term = search.trim().toLowerCase();
  // Urutan hanya sah bila semua subbab aktif tampil.
  const sortable = status === "active" && term === "";
  const all = order ?? data ?? [];
  const rows = all
    .map((item, i) => ({ item, i }))
    .filter(
      ({ item }) =>
        item.title.toLowerCase().includes(term) &&
        (status === "published" ? item.is_published : status === "draft" ? !item.is_published : true),
    );

  async function act(path: string, method: "POST" | "PATCH" | "PUT" | "DELETE", done: string, body?: unknown) {
    setFailure(undefined);
    try {
      await apiFetch(path, { method, body });
      toast.success(done);
      setOrder(null);
      reload();
    } catch (err) {
      setFailure(errorMessage(err));
    }
  }

  const move = (i: number, delta: number) => {
    const next = [...all];
    const [item] = next.splice(i, 1);
    next.splice(i + delta, 0, item!);
    setOrder(next);
  };

  return (
    <section aria-labelledby="subchapters" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 id="subchapters" className="text-xl font-bold">
          Subbab di bab ini
        </h2>
        <Link href={`/admin/subbab/baru?bab=${chapter.id}`} className={buttonClasses()}>
          Tambah Subbab
        </Link>
      </div>
      {chapter.is_published && data && !archived && !data.some((s) => s.is_published) && (
        <Alert tone="warning">Bab ini belum tampil ke siswa karena belum ada subbab terbit.</Alert>
      )}
      <div className="grid gap-2 sm:grid-cols-2">
        <Select
          aria-label="Status subbab"
          value={status}
          onChange={(e) => {
            setStatus(e.target.value);
            setOrder(null);
          }}
        >
          <option value="active">Aktif</option>
          <option value="published">Terbit</option>
          <option value="draft">Draf</option>
          <option value="archived">Diarsipkan</option>
        </Select>
        <Input
          aria-label="Cari subbab"
          placeholder="Cari subbab"
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            setOrder(null);
          }}
        />
      </div>
      {(failure || error) && <Alert tone="error">{failure || error}</Alert>}
      {!data && !error && <Spinner />}
      {data && rows.length === 0 && <EmptyState title="Tidak ada subbab" />}
      <ol className="space-y-2">
        {rows.map(({ item: s, i }) => (
          <li key={s.id}>
            <ChapterRow
              item={s}
              number={archived ? "" : `${n}.${i + 1}`}
              editHref={`/admin/subbab/${s.id}`}
              badges={s.is_premium && <Badge>Premium</Badge>}
              isFirst={i === 0}
              isLast={i === all.length - 1}
              onMove={sortable ? (delta) => move(i, delta) : undefined}
              onPublish={() =>
                act(`/admin/subchapters/${s.id}/publish`, "PATCH", "Status diperbarui", { is_published: !s.is_published })
              }
              onArchive={() => setArchiving(s)}
              onRestore={() => act(`/admin/subchapters/${s.id}/restore`, "POST", "Subbab dipulihkan")}
            >
              {s.practice_time_limit_minutes ? `⏱ ${s.practice_time_limit_minutes} menit` : "Tanpa batas waktu"} ·{" "}
              {s.reveal_answers ? "Kunci ditampilkan" : "Kunci disembunyikan"} · Soal terbit: Mudah{" "}
              {s.question_counts.by_difficulty.EASY} · Sedang {s.question_counts.by_difficulty.MEDIUM} · HOTS{" "}
              {s.question_counts.by_difficulty.HOTS}
            </ChapterRow>
          </li>
        ))}
      </ol>
      {order && (
        <Button
          onClick={() =>
            act("/admin/subchapters/reorder", "PUT", "Urutan disimpan", {
              chapter_id: chapter.id,
              subchapter_ids: order.map((s) => s.id),
            })
          }
        >
          Simpan urutan
        </Button>
      )}
      <ConfirmDialog
        open={archiving !== null}
        title="Arsipkan subbab?"
        description={`"${archiving?.title ?? ""}" akan disembunyikan dari siswa. Bisa dipulihkan.`}
        confirmLabel="Ya, arsipkan"
        tone="danger"
        onCancel={() => setArchiving(null)}
        onConfirm={() => {
          void act(`/admin/subchapters/${archiving!.id}`, "DELETE", "Subbab diarsipkan");
          setArchiving(null);
        }}
      />
    </section>
  );
}
