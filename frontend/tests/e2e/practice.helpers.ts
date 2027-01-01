import type { APIResponse, Page } from "@playwright/test";

import { expect } from "./fixtures";

const LONG = Array.from({ length: 30 }, (_, i) => `x_{${i}}^2`).join("+");

export const data = async <T>(res: APIResponse): Promise<T> => {
  expect(res.ok(), await res.text()).toBe(true);
  return ((await res.json()) as { data: T }).data;
};

export async function admin(page: Page) {
  await data(
    await page.request.post("/api/v1/auth/login", {
      data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
    }),
  );
}

export async function newStudent(page: Page) {
  await data(
    await page.request.post("/api/v1/auth/register", {
      data: {
        name: "Siswa Uji",
        email: `uji-${Date.now()}-${Math.random().toString(36).slice(2)}@mathsmp.test`,
        password: "SiswaDev123",
        grade_level: 9,
        guardian_consent: true,
      },
    }),
  );
}

/** Bab + subbab terbit berisi 6 soal; kunci selalu opsi "benar". */
export async function seedSubchapter(
  page: Page,
  title: string,
  { revealAnswers = false, timeLimitMinutes = 0 } = {},
) {
  await admin(page);
  const publish = async (path: string) =>
    data(await page.request.patch(`${path}/publish`, { data: { is_published: true } }));
  const { id: chapterId } = await data<{ id: string }>(
    await page.request.post("/api/v1/admin/chapters", { data: { grade_id: 9, title } }),
  );
  const { id } = await data<{ id: string }>(
    await page.request.post("/api/v1/admin/subchapters", {
      data: {
        chapter_id: chapterId,
        title: `${title} sub`,
        summary_md: "Ringkasan subbab uji untuk latihan.",
        reveal_answers: revealAnswers,
        practice_time_limit_minutes: timeLimitMinutes,
      },
    }),
  );
  await publish(`/api/v1/admin/chapters/${chapterId}`);
  await publish(`/api/v1/admin/subchapters/${id}`);
  for (let n = 1; n <= 6; n++) {
    const question = await data<{ id: string }>(
      await page.request.post("/api/v1/admin/questions", {
        data: {
          subchapter_id: id,
          difficulty: "EASY",
          question_md: `Soal uji ${n}: $$${LONG}$$`,
          explanation_md: "Karena $x^2$.",
          options: ["benar", "salah satu", "salah dua", "salah tiga"].map((content_md, i) => ({
            content_md,
            is_correct: i === 0,
          })),
        },
      }),
    );
    await publish(`/api/v1/admin/questions/${question.id}`);
  }
  return { chapterId, id };
}

export async function start(page: Page, subchapterId: string, size: number) {
  await page.goto(`/belajar/subbab/${subchapterId}`);
  await page.getByRole("combobox", { name: /Jumlah soal/ }).selectOption(String(size));
  await page.getByRole("button", { name: "Mulai Latihan" }).click();
  await expect(page.getByText(`Soal 1 dari ${size}`)).toBeVisible();
  return page.url();
}
export const option = (page: Page, text: string) =>
  page.getByRole("radio", { name: new RegExp(text) });

export const jump = (page: Page, n: number) =>
  page.getByRole("button", { name: new RegExp(`^Soal ${n}(,|$)`) }).click();

export async function answer(page: Page, n: number, text = "benar") {
  // Klik nomor soal sebelum hydration diabaikan.
  await page.waitForLoadState("networkidle");
  await jump(page, n);
  await option(page, text).check();
  await expect(page.getByText("Tersimpan")).toBeVisible();
}

export async function submit(page: Page) {
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Kumpulkan", exact: true }).click();
  await page.getByRole("button", { name: "Ya, kumpulkan" }).click();
  await expect(page).toHaveURL(/\/hasil$/);
}
