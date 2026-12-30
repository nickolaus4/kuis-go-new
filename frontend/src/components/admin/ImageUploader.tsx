"use client";

import { useRef, useState } from "react";

import { Button, FieldError, Spinner } from "@/components/ui";
import { apiFetch } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";

const TOO_LARGE = "Ukuran gambar maksimal 5 MB";
const UNSUPPORTED = "Format gambar tidak didukung (gunakan PNG, JPG, atau WEBP)";

export type UploadedImage = { id: string; url: string };

export function ImageUploader({
  image,
  onChange,
  error,
}: {
  image: UploadedImage | null;
  onChange: (image: UploadedImage | null) => void;
  error?: string;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [uploading, setUploading] = useState(false);
  const [failure, setFailure] = useState<string>();

  async function upload(file: File) {
    setFailure(undefined);
    if (file.size > 5 * 1024 * 1024) return setFailure(TOO_LARGE);
    const body = new FormData();
    body.append("file", file);
    setUploading(true);
    try {
      onChange(await apiFetch<UploadedImage>("/admin/media", { method: "POST", body }));
    } catch (err) {
      const status = err instanceof ApiError ? err.status : 0;
      setFailure(
        status === 415 ? UNSUPPORTED : status === 413 ? TOO_LARGE : "Gagal mengunggah gambar",
      );
    } finally {
      setUploading(false);
    }
  }

  return (
    <div className="space-y-2">
      <p className="text-sm font-semibold text-slate-800">Gambar soal (opsional)</p>
      {image && (
        // eslint-disable-next-line @next/next/no-img-element -- gambar API sendiri
        <img src={image.url} alt="Gambar soal terpilih" className="max-h-40 max-w-full border" />
      )}
      <input
        ref={input}
        type="file"
        accept="image/png,image/jpeg,image/webp"
        aria-label="Berkas gambar"
        className="hidden"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (file) void upload(file);
        }}
      />
      <div className="flex items-center gap-2">
        <Button variant="secondary" disabled={uploading} onClick={() => input.current?.click()}>
          {image ? "Ganti gambar" : "Unggah gambar"}
        </Button>
        {image && (
          <Button variant="ghost" onClick={() => onChange(null)}>
            Hapus gambar
          </Button>
        )}
        {uploading && <Spinner />}
      </div>
      <FieldError>{failure ?? error}</FieldError>
    </div>
  );
}
