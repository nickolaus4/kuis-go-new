# Kontrak API MathSMP

Dokumen ini wajib diperbarui setiap kali endpoint ditambah atau diubah (lihat `docs/PLAN.md` §7).

## Konvensi

- Base path: `/api/v1`. Browser memanggil lewat origin frontend (`http://localhost:3000/api/v1/...`),
  Next.js meneruskannya ke Go API.
- JSON `snake_case`. ID berupa UUID string. Waktu RFC 3339 UTC.
- Sukses: `{"data": ...}`. List berhalaman: `{"data": [...], "meta": {"page": 1, "page_size": 20, "total": 134}}`
  dengan query `?page=1&page_size=20` (maks 100).
- Error (selalu JSON, termasuk 404/405/500):

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Data yang dikirim tidak valid.",
    "details": [{ "field": "email", "message": "format email tidak valid" }]
  },
  "request_id": "0b9c2f0e-..."
}
```

- Setiap respons membawa header `X-Request-ID` (sama dengan `request_id`). Header `X-Request-ID`
  dari klien dipakai ulang jika formatnya aman (`[A-Za-z0-9._-]{8,64}`).
- Body JSON maksimal 1 MiB; field tak dikenal ditolak (400); data setelah objek JSON pertama ditolak (400).
- Request POST/PUT/PATCH/DELETE dengan header `Origin` di luar `ALLOWED_ORIGINS` → 403 `FORBIDDEN_ORIGIN`.
- Header keamanan di semua respons: `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: DENY`.

## Kode error

| Kode | HTTP | Kapan |
|---|---|---|
| `BAD_REQUEST` | 400 | JSON rusak / kosong / field tak dikenal / tipe salah |
| `UNAUTHENTICATED` | 401 | Belum login / sesi tidak valid |
| `INVALID_CREDENTIALS` | 401 | Email atau password salah |
| `FORBIDDEN` | 403 | Peran tidak berhak |
| `FORBIDDEN_ORIGIN` | 403 | Header `Origin` tidak diizinkan |
| `NOT_ADMIN` | 403 | Login portal admin dengan akun non-admin |
| `ACCOUNT_DISABLED` | 403 | Akun dinonaktifkan |
| `PREMIUM_REQUIRED` | 403 | Subbab premium |
| `RETRY_NOT_ALLOWED` | 409 | Kunci ditampilkan dan latihan subbab sudah pernah dikumpulkan |
| `ATTEMPT_IN_PROGRESS` | 409 | Kunci ditampilkan dan masih ada attempt berjalan |
| `NOT_FOUND` | 404 | Resource/endpoint tidak ada |
| `METHOD_NOT_ALLOWED` | 405 | Metode HTTP salah |
| `EMAIL_TAKEN` | 409 | Email sudah terdaftar |
| `NO_QUESTIONS_AVAILABLE` | 409 | Tidak ada soal terbit untuk kriteria latihan |
| `ATTEMPT_ALREADY_SUBMITTED` | 409 | Ubah jawaban setelah dikumpulkan |
| `ATTEMPT_EXPIRED` | 409 | Simpan jawaban setelah waktu habis |
| `ATTEMPT_NOT_SUBMITTED` | 409 | Minta pembahasan sebelum dikumpulkan |
| `OPTION_IN_USE` | 409 | Hapus opsi yang pernah dipilih siswa |
| `PAYLOAD_TOO_LARGE` | 413 | Body/berkas melebihi batas |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | Berkas bukan PNG/JPEG/WEBP |
| `VALIDATION_ERROR` | 422 | Validasi field gagal (lihat `details`) |
| `PUBLISH_REQUIREMENTS_NOT_MET` | 422 | Syarat terbit belum terpenuhi |
| `RATE_LIMITED` | 429 | Terlalu banyak request |
| `INTERNAL_ERROR` | 500 | Error tak terduga (detail hanya di log) |
| `SERVICE_UNAVAILABLE` | 503 | Dependensi mati |

## Endpoint

| Method | Path | Akses | Task | Keterangan |
|---|---|---|---|---|
| GET | `/healthz` | publik | T-003 | Liveness. `200 {"status":"ok"}` |
| GET | `/readyz` | publik | T-003 | Readiness. `200 {"status":"ready","checks":{"database":"ok","storage":"ok"}}` atau `503` dengan `status:"not_ready"` dan check bernilai `"error"` (detail hanya di log) |
| POST | `/api/v1/auth/register` | publik | T-102 | `{name,email,password,grade_level,guardian_consent}` → `201 {data:{user}}` + cookie; `409 EMAIL_TAKEN`, `422` |
| POST | `/api/v1/auth/login` | publik | T-102 | `{email,password,portal?}` → `200 {data:{user}}` + cookie; `401 INVALID_CREDENTIALS`, `403 ACCOUNT_DISABLED`/`NOT_ADMIN` |
| POST | `/api/v1/auth/logout` | publik | T-102 | `204` (idempoten), hapus sesi & cookie |
| GET | `/api/v1/auth/me` | login | T-102 | `200 {data:{user}}` atau `401` |
| GET | `/api/v1/admin/ping` | admin | T-102 | `200 {data:{ok:true}}`; anonim `401`, siswa `403` |
| POST | `/api/v1/admin/media` | admin | T-204 | `multipart/form-data` field `file` (PNG/JPEG/WEBP, maks 5 MB, 4000×4000) → `201 {data:{id,url,mime_type,size_bytes,width,height,original_filename}}`; `413`, `415`, `422` |
| GET | `/api/v1/media/{id}` | publik | T-204 | Berkas gambar; cache immutable + `ETag`, `If-None-Match` → `304`; `404` |
| GET | `/api/v1/admin/chapters` | admin | T-205 | Query `grade_id`, `q`, `status=active\|published\|draft\|archived` (default `active`) → `200 {data:[chapter]}` |
| POST | `/api/v1/admin/chapters` | admin | T-205 | `{grade_id,title,description_md?}` (maks 5000) → `201`, draf di urutan akhir; `422` |
| GET | `/api/v1/admin/chapters/{id}` | admin | T-205 | Detail; `404` |
| PUT | `/api/v1/admin/chapters/{id}` | admin | T-205 | `{grade_id,title,description_md}`; pindah kelas → urutan akhir; `422` |
| PATCH | `/api/v1/admin/chapters/{id}/publish` | admin | T-205 | `{is_published}` → `200`; `422 PUBLISH_REQUIREMENTS_NOT_MET`; `404` jika diarsipkan |
| PUT | `/api/v1/admin/chapters/reorder` | admin | T-205 | `{grade_id,chapter_ids}` (tepat semua bab aktif) → `204`; `422` |
| DELETE | `/api/v1/admin/chapters/{id}` | admin | T-205 | Arsipkan (idempoten) → `204` |
| POST | `/api/v1/admin/chapters/{id}/restore` | admin | T-205 | Pulihkan sebagai draf di urutan akhir → `200` |

- `bab`: `{id, grade_id, title, description_md, sort_order, is_published, archived_at, subchapter_counts:{total, published}, created_at, updated_at}`. Hitungan tidak menyertakan subbab diarsipkan.
- `user`: `{id, name, email, role, grade_level, created_at}`.

### Subbab (T-801)

| Method | Path | Akses | Task | Keterangan |
|---|---|---|---|---|
| GET | `/api/v1/admin/subchapters` | admin | T-801 | Query `chapter_id`, `grade_id`, `q`, `status=active\|published\|draft\|archived` → `200 {data:[subbab]}` |
| POST | `/api/v1/admin/subchapters` | admin | T-801 | `{chapter_id,title,summary_md,youtube_input?,is_premium?,practice_time_limit_minutes?,reveal_answers?}` → `201`, draf di urutan akhir. Default `false`, `0` (0–180), `true`. Bab tidak ada/diarsipkan `422` |
| GET | `/api/v1/admin/subchapters/{id}` | admin | T-801 | Detail; `404` |
| PUT | `/api/v1/admin/subchapters/{id}` | admin | T-801 | Body sama; `is_premium` dan pengaturan latihan yang tidak dikirim memakai nilai lama; `youtube_input` kosong/null menghapus video; pindah bab → urutan akhir; `422 PUBLISH_REQUIREMENTS_NOT_MET` |
| PATCH | `/api/v1/admin/subchapters/{id}/publish` | admin | T-801 | `{is_published}`; `422 PUBLISH_REQUIREMENTS_NOT_MET`; `404` jika diarsipkan |
| PUT | `/api/v1/admin/subchapters/reorder` | admin | T-801 | `{chapter_id,subchapter_ids}` (tepat semua subbab aktif bab) → `204`; `422` |
| DELETE | `/api/v1/admin/subchapters/{id}` | admin | T-801 | Arsipkan → `204` |
| POST | `/api/v1/admin/subchapters/{id}/restore` | admin | T-801 | Pulihkan sebagai draf di urutan akhir → `200` |

- `subbab`: `{id, chapter_id, chapter_title, grade_id, title, summary_md, youtube_video_id, sort_order, is_published, is_premium, practice_time_limit_minutes, reveal_answers, archived_at, question_counts:{total, published, by_difficulty:{EASY,MEDIUM,HOTS}}, created_at, updated_at}`. `by_difficulty` hanya soal terbit.

### Katalog (T-401)

Subbab tampil bila subbab dan babnya terbit serta tidak diarsipkan; bab tampil bila punya minimal satu
subbab tampil. Hitungan hanya soal terbit. Tidak memuat data soal.

| Method | Path | Akses | Task | Keterangan |
|---|---|---|---|---|
| GET | `/api/v1/grades` | login | T-401 | `200 {data:[{id,name,chapter_count}]}`; `401` |
| GET | `/api/v1/grades/{gradeId}/chapters` | login | T-401 | `200 {data:[{id,title,sort_order,subchapter_count,has_video,locked_count}]}`; kelas di luar 7–9 `404`; `401` |
| GET | `/api/v1/chapters/{id}` | login | T-401 | `200 {data:{id,grade_id,grade_name,title,description_md,subchapters:[{id,title,sort_order,has_video,is_premium,locked,question_counts:{EASY,MEDIUM,HOTS,total}}]}}`; tidak tampil `404`; `401` |
| GET | `/api/v1/subchapters/{id}` | login | T-801 | `200 {data:{id,chapter:{id,title},grade_id,grade_name,title,summary_md,youtube_video_id,is_premium,locked,question_counts,position,total_in_chapter,prev_subchapter:{id,title}\|null,next_subchapter:{id,title}\|null,practice:{time_limit_minutes,reveal_answers,can_start,last_attempt:{id,score,correct_count,total_questions,completed_at}\|null}}}`; sebelum/berikutnya hanya dalam bab yang sama; tidak tampil `404`; `401` |

### Latihan & progres (T-502 - T-504)

Semua butuh login (STUDENT atau ADMIN). Attempt milik orang lain dijawab `404`.

| Method | Path | Task | Keterangan |
|---|---|---|---|
| POST | `/api/v1/attempts` | T-502 | `{subchapter_id,question_count?:5..20,difficulty_mode?:EASY\|MEDIUM\|HOTS\|MIXED (default MIXED)}` -> `201` payload attempt; `404` subbab tidak tampil; `409 NO_QUESTIONS_AVAILABLE`; `422`; `timed` ditolak `400`; waktu dari `practice_time_limit_minutes`. Bila `reveal_answers` (non-ADMIN): `409 RETRY_NOT_ALLOWED` / `ATTEMPT_IN_PROGRESS` (T-802) |
| GET | `/api/v1/attempts/{id}` | T-502 | Payload attempt tanpa kunci dan pembahasan |
| PUT | `/api/v1/attempts/{id}/answers/{questionId}` | T-502 | `{selected_option_id:uuid\|null}` -> `200`; `409 ATTEMPT_ALREADY_SUBMITTED` / `ATTEMPT_EXPIRED` (toleransi 10 detik); `422` opsi soal lain |
| POST | `/api/v1/attempts/{id}/submit` | T-503 | Tanpa body atau `{}` (field lain `400`); idempoten -> `{attempt_id,score,correct_count,total_questions,duration_seconds,progress:{best_score,last_score,accuracy_pct,attempts_count}}` |
| GET | `/api/v1/attempts/{id}/review` | T-504 | `{answers_revealed,attempt (+wrong_count,unanswered_count),subchapter,items[]}` dengan kunci, `key_changed`, pembahasan; `items:[]` bila `reveal_answers=false`; `409 ATTEMPT_NOT_SUBMITTED` |
| GET | `/api/v1/me/attempts/active?subchapter_id=` | T-502 | Attempt berjalan terbaru atau `null` |
| GET | `/api/v1/me/attempts?subchapter_id=&page=&page_size=` | T-504 | Riwayat `SUBMITTED`, terbaru dulu, `meta` paginasi; item memuat `subchapter_id,subchapter_title,chapter_title` |
| GET | `/api/v1/me/progress` | T-504 | `{summary,subchapters[],needs_review[],not_started[]}`; `needs_review` = skor terakhir < 70; item `subchapters`/`needs_review` memuat `can_retry`, `last_attempt_id` |

- `subchapter` pada attempt: `{id,title,chapter_id,chapter_title,grade_id}`; review menambah `youtube_video_id`.
- Item progres: `{subchapter_id,subchapter_title,chapter_id,chapter_title,grade_id,best_score,last_score,accuracy_pct,attempts_count,last_attempt_at,needs_review}`. `not_started`: `[{subchapter_id,title,chapter_id,chapter_title}]`.

- `PUT /api/v1/admin/questions/{id}`: `409 OPTION_IN_USE` bila opsi yang dihapus sudah pernah dipilih siswa.

### Admin siswa & akun mandiri (T-601)

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| GET | `/api/v1/admin/stats` | admin | `{students_total,students_active_7d,attempts_7d,chapters:{published,draft},subchapters:{published,draft},questions:{published,draft,by_grade},hardest_questions}`. Aktif 7 hari = login, daftar, atau mulai latihan. `by_grade` termasuk draf. `hardest_questions[]` memuat `subchapter_title` dan `chapter_title` |
| GET | `/api/v1/admin/students` | admin | Query `q`, `grade=7..9`, `status=active\|inactive`, `page`, `page_size` (maks 100); `422` |
| POST | `/api/v1/admin/students` | admin | `{name,email,grade_level,password?,guardian_consent}` → `201 {student,temporary_password|null}`, `Cache-Control: no-store`, tanpa sesi; `409 EMAIL_TAKEN`, `422` |
| GET | `/api/v1/admin/students/{id}` | admin | `{student,progress,attempts}` (20 terakhir), item memuat `subchapter_title`, `chapter_title`; bukan siswa `404` |
| PATCH | `/api/v1/admin/students/{id}` | admin | `{is_active?,grade_level?}`; nonaktif menghapus semua sesi; `404`, `422` |
| POST | `/api/v1/admin/students/{id}/reset-password` | admin | `{temporary_password}` sekali; semua sesi dihapus; `404` |
| PATCH | `/api/v1/me` | login | `{name?,grade_level?}` (kelas hanya siswa); `422` |
| PUT | `/api/v1/me/password` | login | `{current_password,new_password}`; sesi lain dihapus; `422`, `429` |

### Premium (T-603)

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| POST | `/api/v1/admin/students/{id}/premium` | admin | `{months: 1..12, note?}` (note maks. 500) → `200` detail siswa. Masa premium menumpuk. `404`, `422` |
| DELETE | `/api/v1/admin/students/{id}/premium/{grantId}` | admin | Cabut grant → `200` detail siswa; `404` |

- Detail siswa menambah `premium_grants:[{id, starts_at, ends_at, note, revoked_at, created_at}]`.
- `GET /auth/me` menambah `premium:{active, ends_at}`. ADMIN: `active:true`, `ends_at:null`.
- `is_premium` diatur per subbab. `locked_count` pada kartu bab = jumlah subbab terkunci (0 untuk ADMIN/premium aktif).
- `GET /subchapters/{id}` terkunci: `200`, `locked:true`, `summary_md` dan `youtube_video_id` `null`.
- `POST /attempts` di subbab terkunci: `403 PREMIUM_REQUIRED`. Attempt berjalan tetap bisa disubmit dan direview.

### Soal (T-206)

| Method | Path | Akses | Task | Keterangan |
|---|---|---|---|---|
| GET | `/api/v1/admin/questions` | admin | T-206 | Query `subchapter_id`, `chapter_id` (bab), `grade_id`, `difficulty`, `status`, `q`, `page`, `page_size` (maks 100) → `200 {data:[item],meta}` |
| POST | `/api/v1/admin/questions` | admin | T-206 | `{subchapter_id,difficulty,question_md,image_asset_id?,explanation_md,explanation_youtube_input?,options:[{id?,content_md,is_correct}]}` → `201`; 2–5 opsi, tepat satu kunci; `422` |
| GET | `/api/v1/admin/questions/{id}` | admin | T-206 | Detail; `404` |
| PUT | `/api/v1/admin/questions/{id}` | admin | T-206 | Body sama; opsi ber-`id` diperbarui, tanpa `id` ditambah, yang tidak dikirim dihapus; urutan array = `position` |
| PATCH | `/api/v1/admin/questions/{id}/publish` | admin | T-206 | `{is_published}`; `422 PUBLISH_REQUIREMENTS_NOT_MET`; `404` jika diarsipkan |
| DELETE | `/api/v1/admin/questions/{id}` | admin | T-206 | Arsipkan → `204` |
| POST | `/api/v1/admin/questions/{id}/restore` | admin | T-206 | Pulihkan sebagai draf → `200` |

- `item`: `{id, subchapter_id, subchapter_title, chapter_id, chapter_title, grade_id, difficulty, question_excerpt, has_image, is_published, archived_at, updated_at}`.
- Detail: `{id, subchapter_id, chapter_id (hanya baca), difficulty, question_md, image:{id,url}|null, explanation_md, explanation_youtube_id, options:[{id,position,label,content_md,is_correct}], is_published, archived_at, created_at, updated_at}`.
- Cookie `msmp_session`: `HttpOnly; Path=/; SameSite=Lax`, `Secure` jika `COOKIE_SECURE=true`.
- Rate limit: register+login `AUTH_RATE_LIMIT_PER_MINUTE` per IP (default 10); login gagal 5 per 15 menit
  per email. Keduanya `429 RATE_LIMITED` + `Retry-After`.

> Endpoint `/healthz` dan `/readyz` berada di luar `/api/v1` dan tidak diteruskan oleh proxy Next.js.

Payload `GET /attempts/{id}` memuat `reveal_answers` (nilai subbab saat ini). Submit saat `reveal_answers=true` ikut memfinalisasi attempt berjalan lain di subbab yang sama.
