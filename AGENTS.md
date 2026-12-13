# Instruksi untuk AI agent

Proyek: **MathSMP** — aplikasi latihan soal matematika SMP (Go + Next.js + PostgreSQL + SeaweedFS).

1. **Sumber kebenaran:** `docs/PLAN.md`. Bagian §4 (keputusan teknis) bersifat mengikat; §7 berisi
   aturan kerja dan Definition of Done. Kerjakan task **berurutan** sesuai §8.
2. **Status saat ini:** Fase 0 dan Fase 1 (T-001–T-106) selesai. Selesaikan butir
   "Belum diverifikasi" (Docker) di `docs/PROGRESS.md`, lalu lanjut ke **T-201**.
   Setiap migrasi baru: jalankan `make db-export` dan buat file `database/upgrade/` (ADR-007).
3. **Setiap task:** jalankan semua butir "Ekspektasi hasil saat testing", lalu `make check`;
   catat hasilnya di `docs/PROGRESS.md`; update `docs/api.md` untuk endpoint baru; commit
   `feat(T-xxx): ...`.
4. **Penyimpangan dari rencana** dicatat di `docs/DECISIONS.md` (format ADR singkat).
5. **Jangan** mengubah migrasi yang sudah di-commit (buat baru via `make migrate-new name=...`),
   jangan commit `.env`/kredensial, dan jangan melemahkan keamanan demi membuat test lulus.
6. **Frontend:** baca `frontend/AGENTS.md`; dokumentasi Next.js versi terpasang ada di
   `frontend/node_modules/next/dist/docs/`. Cache Components aktif → baca cookies/data per-request
   hanya di dalam `<Suspense>`.
7. **Backend:** pola `handler → service → repository (sqlc)`; error lewat `httpx.AppError`
   (`httpx.H` / `httpx.Fail`); binding lewat `httpx.BindJSON`; test integrasi memakai
   `testutil.NewTestDB` (DB `*_test`).
8. Teks UI dalam Bahasa Indonesia; kode/identifier dalam bahasa Inggris.
