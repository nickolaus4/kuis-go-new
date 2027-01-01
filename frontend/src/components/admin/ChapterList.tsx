"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";

import {
  Alert,
  Button,
  buttonClasses,
  ConfirmDialog,
  EmptyState,
  Input,
  Select,
  Spinner,
  useToast,
} from "@/components/ui";
import { apiFetch } from "@/lib/api/client";

import { ChapterRow } from "./ChapterRow";
import { errorMessage, GRADES, useLoad, type Chapter } from "./shared";

export function ChapterList() {
  const router = useRouter();
  const toast = useToast();
  const params = useSearchParams();
  const grade = Number(params.get("kelas")) || 7;
  const status = params.get("status") ?? "active";
  const [search, setSearch] = useState("");
  const query = new URLSearchParams({ grade_id: String(grade), status, q: search });
  const { data, error, reload } = useLoad<Chapter[]>(`/admin/chapters?${query}`, apiFetch);
  const [order, setOrder] = useState<Chapter[] | null>(null);
  const [archiving, setArchiving] = useState<Chapter | null>(null);
  const [failure, setFailure] = useState<string>();

  const rows = order ?? data ?? [];
  // Urutan hanya sah bila semua bab aktif tampil.
  const sortable = status === "active" && search.trim() === "";

  const go = (kelas: number, next: string) => {
    setOrder(null);
    setFailure(undefined);
    router.replace(`/admin/bab?kelas=${kelas}&status=${next}`);
  };

  async function act(
    path: string,
    method: "POST" | "PATCH" | "PUT" | "DELETE",
    done: string,
    body?: unknown,
  ) {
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
    const next = [...rows];
    const [item] = next.splice(i, 1);
    next.splice(i + delta, 0, item!);
    setOrder(next);
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Bab</h1>
        <Link href={`/admin/bab/baru?kelas=${grade}`} className={buttonClasses()}>
          Tambah Bab
        </Link>
      </div>
      <div className="flex gap-2">
        {GRADES.map((g) => (
          <Button
            key={g}
            variant={g === grade ? "primary" : "secondary"}
            aria-pressed={g === grade}
            onClick={() => go(g, status)}
          >
            Kelas {g}
          </Button>
        ))}
      </div>
      <div className="grid gap-2 sm:grid-cols-2">
        <Select aria-label="Status" value={status} onChange={(e) => go(grade, e.target.value)}>
          <option value="active">Aktif</option>
          <option value="published">Terbit</option>
          <option value="draft">Draf</option>
          <option value="archived">Diarsipkan</option>
        </Select>
        <Input
          aria-label="Cari judul"
          placeholder="Cari judul"
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            setOrder(null);
          }}
        />
      </div>
      {(failure || error) && <Alert tone="error">{failure || error}</Alert>}
      {!data && !error && <Spinner />}
      {data && rows.length === 0 && <EmptyState title="Tidak ada bab" />}
      <ol className="space-y-2">
        {rows.map((ch, i) => (
          <li key={ch.id}>
            <ChapterRow
              item={ch}
              number={`${i + 1}.`}
              editHref={`/admin/bab/${ch.id}`}
              isFirst={i === 0}
              isLast={i === rows.length - 1}
              onMove={sortable ? (delta) => move(i, delta) : undefined}
              onPublish={() =>
                act(`/admin/chapters/${ch.id}/publish`, "PATCH", "Status diperbarui", {
                  is_published: !ch.is_published,
                })
              }
              onArchive={() => setArchiving(ch)}
              onRestore={() => act(`/admin/chapters/${ch.id}/restore`, "POST", "Bab dipulihkan")}
            >
              {ch.subchapter_counts.total} subbab ({ch.subchapter_counts.published} terbit)
            </ChapterRow>
          </li>
        ))}
      </ol>
      {order && (
        <Button
          onClick={() =>
            act("/admin/chapters/reorder", "PUT", "Urutan disimpan", {
              grade_id: grade,
              chapter_ids: order.map((c) => c.id),
            })
          }
        >
          Simpan urutan
        </Button>
      )}
      <ConfirmDialog
        open={archiving !== null}
        title="Arsipkan bab?"
        description={`"${archiving?.title ?? ""}" akan disembunyikan dari siswa. Bisa dipulihkan.`}
        confirmLabel="Ya, arsipkan"
        tone="danger"
        onCancel={() => setArchiving(null)}
        onConfirm={() => {
          void act(`/admin/chapters/${archiving!.id}`, "DELETE", "Bab diarsipkan");
          setArchiving(null);
        }}
      />
    </div>
  );
}
