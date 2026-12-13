# Frontend — Next.js 16

Aplikasi web MathSMP (App Router, TypeScript, Tailwind CSS v4).
Cara menjalankan seluruh proyek ada di [README utama](../README.md).

| Perintah                    | Fungsi                                       |
| --------------------------- | -------------------------------------------- |
| `pnpm dev`                  | Server development (http://localhost:3000)   |
| `pnpm build` / `pnpm start` | Build & jalankan mode produksi               |
| `pnpm lint`                 | ESLint                                       |
| `pnpm typecheck`            | Pemeriksaan TypeScript                       |
| `pnpm test`                 | Unit test (Vitest)                           |
| `pnpm e2e`                  | E2E (Playwright; stack harus sudah berjalan) |
| `pnpm format`               | Prettier                                     |

Catatan penting:

- **Variabel lingkungan** dibaca dari `.env` di root repo bila dijalankan lewat `make dev-frontend`.
  Jika menjalankan `pnpm dev` langsung, salin dulu: `cp ../.env .env.local`.
- **API**: browser memanggil `/api/v1/...` (same-origin); `next.config.ts` meneruskannya ke Go API
  (`BACKEND_INTERNAL_URL`). Dari Server Component gunakan `serverFetch` (`src/lib/api/server.ts`),
  dari Client Component gunakan `apiFetch` (`src/lib/api/client.ts`).
- **Cache Components aktif** (default Next.js 16.5): komponen yang membaca `cookies()`/`headers()`
  atau data per-request harus berada di dalam `<Suspense>`.
- **Dokumentasi Next.js versi terpasang** ada di `node_modules/next/dist/docs/` — baca sebelum
  menulis kode (lihat `AGENTS.md`).
