"use client";

import { useState } from "react";

import {
  Alert,
  Badge,
  Button,
  Card,
  Checkbox,
  ChoiceGroup,
  ConfirmDialog,
  EmptyState,
  FormField,
  Input,
  Pagination,
  PasswordInput,
  Select,
  Skeleton,
  Spinner,
  Textarea,
  useToast,
} from "@/components/ui";

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="space-y-3">
      <h2 className="text-lg font-bold text-slate-900">{title}</h2>
      {children}
    </section>
  );
}

export function Gallery() {
  const toast = useToast();
  const [grade, setGrade] = useState<string>();
  const [dialog, setDialog] = useState(false);
  const [page, setPage] = useState(1);

  return (
    <div className="space-y-10">
      <Section title="Tombol">
        <div className="flex flex-wrap gap-2">
          <Button>Simpan</Button>
          <Button variant="secondary">Batal</Button>
          <Button variant="ghost">Lihat semua</Button>
          <Button variant="danger">Arsipkan</Button>
          <Button loading>Menyimpan</Button>
          <Button disabled>Nonaktif</Button>
          <Button size="sm">Kecil</Button>
          <Button size="lg">Besar</Button>
        </div>
      </Section>

      <Section title="Form">
        <Card className="max-w-md space-y-4">
          <FormField label="Nama" hint="Sesuai rapor.">
            <Input placeholder="Budi Santoso" />
          </FormField>
          <FormField label="Email" error="Format email tidak valid">
            <Input defaultValue="budi@" />
          </FormField>
          <FormField label="Kata sandi">
            <PasswordInput />
          </FormField>
          <FormField label="Bab">
            <Select defaultValue="">
              <option value="" disabled>
                Pilih bab
              </option>
              <option>Bilangan Bulat</option>
            </Select>
          </FormField>
          <FormField label="Ringkasan">
            <Textarea />
          </FormField>
          <ChoiceGroup
            name="kelas"
            legend="Kelas"
            value={grade}
            onChange={setGrade}
            options={["7", "8", "9"].map((v) => ({ value: v, label: `Kelas ${v}` }))}
          />
          <Checkbox id="setuju" label="Saya setuju" />
        </Card>
      </Section>

      <Section title="Umpan balik">
        <div className="space-y-2">
          <Alert tone="info">Materi baru tersedia.</Alert>
          <Alert tone="success">Perubahan disimpan.</Alert>
          <Alert tone="warning">Soal ini belum punya pembahasan.</Alert>
          <Alert tone="error" title="Gagal menyimpan">
            Periksa koneksi lalu coba lagi.
          </Alert>
        </div>
        <div className="flex flex-wrap gap-2">
          <Badge>Draf</Badge>
          <Badge tone="primary">Kelas 8</Badge>
          <Badge tone="success">Terbit</Badge>
          <Badge tone="warning">Sedang</Badge>
          <Badge tone="danger">HOTS</Badge>
          <Badge tone="marker">Kunci</Badge>
        </div>
        <div className="flex items-center gap-4">
          <Spinner />
          <Skeleton className="h-6 w-40" />
          <Button variant="secondary" onClick={() => toast.success("Perubahan disimpan")}>
            Tampilkan toast
          </Button>
        </div>
      </Section>

      <Section title="Dialog & paginasi">
        <Button variant="danger" onClick={() => setDialog(true)}>
          Arsipkan bab
        </Button>
        <ConfirmDialog
          open={dialog}
          tone="danger"
          title="Arsipkan bab ini?"
          description="Bab tidak tampil lagi untuk siswa. Kamu bisa memulihkannya kapan saja."
          confirmLabel="Arsipkan"
          onConfirm={() => setDialog(false)}
          onCancel={() => setDialog(false)}
        />
        <Pagination page={page} pageSize={20} total={134} onPageChange={setPage} />
      </Section>

      <Section title="Keadaan kosong">
        <EmptyState
          title="Belum ada soal di bab ini"
          description="Tambahkan soal pertama, mulai dari tingkat mudah."
          action={<Button>Tambah soal</Button>}
        />
      </Section>
    </div>
  );
}
