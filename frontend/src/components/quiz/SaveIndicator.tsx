"use client";

import { Button } from "@/components/ui";

import type { SaveState } from "./useAutosave";

export function SaveIndicator({
  state,
  failed,
  onRetry,
}: {
  state?: SaveState;
  failed: boolean;
  onRetry: () => void;
}) {
  return (
    <div className="flex min-h-11 flex-wrap items-center gap-3 text-sm">
      <span className="text-slate-600" aria-live="polite">
        {state === "saving" && "Menyimpan…"}
        {state === "saved" && "Tersimpan"}
      </span>
      {failed && (
        <>
          <span role="alert" className="text-danger">
            Gagal menyimpan
          </span>
          <Button variant="secondary" onClick={onRetry}>
            Coba lagi
          </Button>
        </>
      )}
    </div>
  );
}
