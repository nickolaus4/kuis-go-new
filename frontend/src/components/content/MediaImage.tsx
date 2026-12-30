"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";

/** Gambar dari /api/v1/media; ketuk untuk memperbesar. */
export function MediaImage({ src, alt }: { src: string; alt?: string }) {
  const [zoomed, setZoomed] = useState(false);
  const label = alt || "Gambar soal";

  useEffect(() => {
    if (!zoomed) return;
    const close = (e: KeyboardEvent) => e.key === "Escape" && setZoomed(false);
    window.addEventListener("keydown", close);
    return () => window.removeEventListener("keydown", close);
  }, [zoomed]);

  return (
    <>
      <button
        type="button"
        className="block max-w-full cursor-zoom-in"
        aria-label={`Perbesar: ${label}`}
        onClick={() => setZoomed(true)}
      >
        {/* eslint-disable-next-line @next/next/no-img-element -- gambar API sendiri, tanpa optimasi Next */}
        <img src={src} alt={label} loading="lazy" decoding="async" className="h-auto max-w-full" />
      </button>
      {zoomed &&
        createPortal(
          <div
            role="dialog"
            aria-modal="true"
            aria-label={label}
            className="fixed inset-0 z-50 flex items-center justify-center bg-primary-800/90 p-4"
            onClick={() => setZoomed(false)}
          >
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={src} alt={label} className="max-h-full max-w-full bg-white" />
            <button
              type="button"
              autoFocus
              className="absolute top-3 right-3 min-h-11 rounded-md bg-white px-3 font-semibold"
            >
              Tutup
            </button>
          </div>,
          document.body,
        )}
    </>
  );
}
