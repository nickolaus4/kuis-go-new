"use client";

import { Alert, Button } from "@/components/ui";

export default function ErrorPage({ retry }: { retry: () => void }) {
  return (
    <div className="space-y-4">
      <Alert tone="error">Daftar bab gagal dimuat.</Alert>
      <Button onClick={() => retry()}>Coba lagi</Button>
    </div>
  );
}
