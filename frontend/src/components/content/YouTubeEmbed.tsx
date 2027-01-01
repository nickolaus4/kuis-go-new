"use client";

import { useLayoutEffect, useState } from "react";

import { isVideoId } from "@/lib/youtube";

/** Facade: iframe baru dimuat setelah diklik (ringan & menjaga privasi). */
export function YouTubeEmbed({ videoId, title }: { videoId: string; title: string }) {
  const [playing, setPlaying] = useState<string | null>(null);
  // Cache Components hanya menyembunyikan halaman lama (<Activity>); lepas iframe agar video berhenti.
  useLayoutEffect(() => () => setPlaying(null), []);
  if (!isVideoId(videoId)) return null;

  return (
    <figure className="w-full max-w-2xl">
      <div className="relative aspect-video overflow-hidden rounded-lg bg-slate-900">
        {playing === videoId ? (
          <iframe
            className="size-full"
            src={`https://www.youtube-nocookie.com/embed/${videoId}?autoplay=1&rel=0&playsinline=1`}
            title={title}
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
            allowFullScreen
            referrerPolicy="strict-origin-when-cross-origin"
            loading="lazy"
          />
        ) : (
          <button
            type="button"
            className="group size-full"
            aria-label={`Putar video: ${title}`}
            onClick={() => setPlaying(videoId)}
          >
            {/* eslint-disable-next-line @next/next/no-img-element -- thumbnail pihak ketiga */}
            <img
              src={`https://i.ytimg.com/vi/${videoId}/hqdefault.jpg`}
              alt=""
              loading="lazy"
              className="size-full object-cover"
            />
            <span
              aria-hidden
              className="absolute top-1/2 left-1/2 -translate-1/2 rounded-xl bg-danger px-5 py-3 text-xl text-white group-hover:brightness-110"
            >
              ▶
            </span>
          </button>
        )}
      </div>
      <figcaption className="mt-1 text-xs text-slate-600">Video diputar dari YouTube</figcaption>
    </figure>
  );
}
