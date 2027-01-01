"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";

import { Alert, Badge, buttonClasses, EmptyState, Input, Pagination, Select, Spinner } from "@/components/ui";
import { apiFetchPage } from "@/lib/api/client";

import { GRADES, useLoad } from "./shared";

export type Student = {
  id: string;
  name: string;
  email: string;
  grade_level: number | null;
  is_active: boolean;
  created_at: string;
  last_login_at: string | null;
  attempts_count: number;
};

export function StudentList() {
  const router = useRouter();
  const params = useSearchParams();
  const get = (key: string) => params.get(key) ?? "";
  const query = new URLSearchParams();
  for (const key of ["q", "grade", "status", "page"]) {
    if (get(key)) query.set(key, get(key));
  }
  const { data, error } = useLoad(`/admin/students?${query}`, apiFetchPage<Student>);

  /** Filter disimpan di URL; mengubah filter kembali ke halaman 1. */
  const set = (key: string, value: string) => {
    const next = new URLSearchParams(query);
    next.delete("page");
    if (value) next.set(key, value);
    else next.delete(key);
    router.replace(`/admin/siswa?${next}`);
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-3xl font-extrabold tracking-tight text-primary-700">Siswa</h1>
        <Link href="/admin/siswa/baru" className={buttonClasses()}>
          Tambah Siswa
        </Link>
      </div>
      <div className="grid gap-2 sm:grid-cols-3">
        <Input
          aria-label="Cari siswa"
          placeholder="Nama atau email, lalu Enter"
          defaultValue={get("q")}
          onKeyDown={(e) => e.key === "Enter" && set("q", e.currentTarget.value)}
        />
        <Select
          aria-label="Kelas"
          value={get("grade")}
          onChange={(e) => set("grade", e.target.value)}
        >
          <option value="">Semua kelas</option>
          {GRADES.map((g) => (
            <option key={g} value={g}>
              Kelas {g}
            </option>
          ))}
        </Select>
        <Select
          aria-label="Status"
          value={get("status")}
          onChange={(e) => set("status", e.target.value)}
        >
          <option value="">Semua status</option>
          <option value="active">Aktif</option>
          <option value="inactive">Nonaktif</option>
        </Select>
      </div>
      {error && <Alert tone="error">{error}</Alert>}
      {!data && !error && <Spinner />}
      {data?.data.length === 0 && <EmptyState title="Tidak ada siswa" />}
      <ul className="space-y-2">
        {data?.data.map((s) => (
          <li
            key={s.id}
            className="flex flex-wrap items-center justify-between gap-2 rounded-card border border-slate-200 bg-card p-3 shadow-card"
          >
            <div className="min-w-0 break-words">
              <Link
                href={`/admin/siswa/${s.id}`}
                className="inline-flex min-h-11 items-center font-semibold text-primary-600 underline underline-offset-4"
              >
                {s.name}
              </Link>
              <p className="text-sm text-slate-600">
                {s.email} · Kelas {s.grade_level} · {s.attempts_count} latihan
              </p>
            </div>
            <Badge tone={s.is_active ? "success" : "danger"}>
              {s.is_active ? "Aktif" : "Nonaktif"}
            </Badge>
          </li>
        ))}
      </ul>
      {data && (
        <Pagination
          page={data.meta.page}
          pageSize={data.meta.page_size}
          total={data.meta.total}
          onPageChange={(p) => set("page", String(p))}
        />
      )}
    </div>
  );
}
