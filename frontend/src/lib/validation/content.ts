import { z } from "zod";

import { normalizeYouTube } from "@/lib/youtube";

const video = z
  .string()
  .refine((v) => normalizeYouTube(v).ok, "Link atau ID video YouTube tidak valid");

const grade = z.number().int().min(7, "pilih kelas 7, 8, atau 9").max(9);
const title = z
  .string()
  .trim()
  .min(3, "judul harus 3–150 karakter")
  .max(150, "judul harus 3–150 karakter");

export const chapterSchema = z.object({
  grade_id: grade,
  title,
  description_md: z.string().max(5000, "maksimal 5000 karakter"),
});

const minutes = "isi 0–180 menit";

export const subchapterSchema = z.object({
  chapter_id: z.string().min(1, "Pilih bab"),
  title,
  summary_md: z.string().max(20000, "maksimal 20000 karakter"),
  youtube_input: video,
  is_premium: z.boolean(),
  practice_time_limit_minutes: z.number(minutes).int(minutes).min(0, minutes).max(180, minutes),
  reveal_answers: z.boolean(),
});

export const questionSchema = z.object({
  subchapter_id: z.string().min(1, "Pilih subbab"),
  difficulty: z.enum(["EASY", "MEDIUM", "HOTS"]),
  question_md: z.string().trim().min(1, "Teks soal wajib diisi").max(10000),
  image_asset_id: z.string().nullable(),
  explanation_md: z.string().max(20000),
  explanation_youtube_input: video,
  options: z
    .array(
      z.object({
        id: z.string().optional(),
        content_md: z.string().trim().min(1, "Isi semua opsi").max(2000),
        is_correct: z.boolean(),
      }),
    )
    .min(2)
    .max(5)
    .refine((o) => o.filter((x) => x.is_correct).length === 1, "Pilih satu kunci jawaban"),
});

/** Pesan pertama per field, dengan kunci seperti detail error server (mis. options.0.content_md). */
export function fieldErrors(error: z.ZodError): Record<string, string> {
  const out: Record<string, string> = {};
  for (const issue of error.issues) out[issue.path.join(".")] ??= issue.message;
  return out;
}
