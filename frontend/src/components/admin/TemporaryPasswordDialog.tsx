import type { ReactNode } from "react";

import { ConfirmDialog } from "@/components/ui";

export function TemporaryPasswordDialog({
  title,
  password,
  onClose,
  children,
}: {
  title: string;
  password?: string;
  onClose: () => void;
  children?: ReactNode;
}) {
  return (
    <ConfirmDialog
      open={password !== undefined}
      title={title}
      description={
        <>
          <code className="block text-xl font-bold select-all" data-testid="temporary-password">
            {password}
          </code>
          <p className="mt-2">Catat dan berikan ke siswa; tidak akan ditampilkan lagi.</p>
          {children}
        </>
      }
      confirmLabel="Salin"
      cancelLabel="Tutup"
      tone="primary"
      onCancel={onClose}
      // ponytail: clipboard butuh HTTPS/localhost; teks tetap bisa dipilih manual (select-all).
      onConfirm={() => void navigator.clipboard?.writeText(password ?? "")}
    />
  );
}