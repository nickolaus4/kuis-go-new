// Cermin backend/internal/youtube; paritas dijaga testdata/youtube_cases.json.

export type YouTubeResult = { ok: true; id: string | null } | { ok: false };

const ID = /^[A-Za-z0-9_-]{11}$/;
const HOSTS = [
  "youtube.com",
  "www.youtube.com",
  "m.youtube.com",
  "youtube-nocookie.com",
  "www.youtube-nocookie.com",
];

export const isVideoId = (s: string) => ID.test(s);

export function normalizeYouTube(input: string): YouTubeResult {
  let s = input.trim();
  if (s === "") return { ok: true, id: null };
  if (ID.test(s)) return { ok: true, id: s };
  if (!s.includes("://")) s = `https://${s}`;

  let url: URL;
  try {
    url = new URL(s);
  } catch {
    return { ok: false };
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") return { ok: false };

  const parts = url.pathname.replace(/^\/+|\/+$/g, "").split("/");
  let id = "";
  if (url.host === "youtu.be") {
    if (parts.length === 1) id = parts[0] ?? "";
  } else if (HOSTS.includes(url.host)) {
    if (parts.length === 1 && parts[0] === "watch") id = url.searchParams.get("v") ?? "";
    else if (parts.length === 2 && ["embed", "shorts", "live", "v"].includes(parts[0] ?? ""))
      id = parts[1] ?? "";
  }
  if (!ID.test(id) || id === "videoseries" || id === "live_stream") return { ok: false };
  return { ok: true, id };
}
