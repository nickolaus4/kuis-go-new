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

/** Bab terbit berisi 6 soal; kunci selalu opsi "benar". */
export async function seedChapter(page: Page, title: string) {
  await admin(page);
  const { id } = await data<{ id: string }>(
    await page.request.post("/api/v1/admin/chapters", {
      data: { grade_id: 9, title, summary_md: "Ringkasan bab uji untuk latihan." },
    }),
  );
  const publish = async (path: string) =>
    data(await page.request.patch(`${path}/publish`, { data: { is_published: true } }));
  await publish(`/api/v1/admin/chapters/${id}`);
  for (let n = 1; n <= 6; n++) {
    const question = await data<{ id: string }>(
      await page.request.post("/api/v1/admin/questions", {
        data: {
          chapter_id: id,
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
  return id;
}

export async function start(page: Page, chapterId: string, size: number, timed = false) {
  await page.goto(`/belajar/bab/${chapterId}`);
  await page.getByRole("combobox", { name: /Jumlah soal/ }).selectOption(String(size));
  if (timed) await page.getByRole("checkbox", { name: /Pakai timer/ }).check();
  await page.getByRole("button", { name: "Mulai Latihan" }).click();
  await expect(page.getByText(`Soal 1 dari ${size}`)).toBeVisible();
  return page.url();
}

export const option = (page: Page, text: string) =>
  page.getByRole("radio", { name: new RegExp(text) });

export const jump = (page: Page, n: number) =>
  page.getByRole("button", { name: new RegExp(`^Soal ${n}(,|$)`) }).click();

export async function answer(page: Page, n: number, text = "benar") {
  await jump(page, n);
  await option(page, text).check();
  await expect(page.getByText("Tersimpan")).toBeVisible();
}

export async function submit(page: Page) {
  await page.getByRole("button", { name: "Kumpulkan", exact: true }).click();
  await page.getByRole("button", { name: "Ya, kumpulkan" }).click();
  await expect(page).toHaveURL(/\/hasil$/);
}
