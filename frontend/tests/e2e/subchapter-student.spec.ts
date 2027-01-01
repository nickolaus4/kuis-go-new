// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { admin, answer, data, newStudent, seedSubchapter, start, submit } from "./practice.helpers";

const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
type Item = { id: string; title: string };

async function subchapterId(page: Page, title: string) {
  await admin(page);
  const items = await data<Item[]>(await page.request.get("/api/v1/admin/subchapters"));
  return items.find((s) => s.title === title)!.id;
}

test("tombol kembali, Mulai belajar, bab satu subbab, bab draf 404", async ({ page }) => {
  const pythagoras = await subchapterId(page, "Teorema Pythagoras");
  const draft = await data<Item>(
    await page.request.post("/api/v1/admin/chapters", {
      data: { grade_id: 9, title: `Bab Draf ${Date.now()}` },
    }),
  );
  await newStudent(page);

  await page.goto("/belajar/kelas/7");
  await page.getByRole("link").filter({ hasText: "Bilangan dan Aljabar" }).click();
  const main = page.getByRole("main");
  await expect(page.getByRole("heading", { level: 1, name: "Bilangan dan Aljabar" })).toBeVisible();
  await expect(main).not.toContainText("Himpunan");
  await main.getByRole("link", { name: "Mulai belajar" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bilangan Bulat" })).toBeVisible();
  const nav = page.getByRole("navigation", { name: "Navigasi subbab" });
  await expect(nav.getByRole("link")).toHaveText([/Bentuk Aljabar/]);
  await main.getByRole("link", { name: /Kembali ke bab Bilangan dan Aljabar/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bilangan dan Aljabar" })).toBeVisible();
  await main.getByRole("link", { name: /Kembali ke daftar bab/ }).click();
  await expect(page).toHaveURL(/\/belajar\/kelas\/7$/);

  await page.goto(`/belajar/subbab/${pythagoras}`);
  await main.getByRole("link", { name: "Selesai bab ✓" }).click();
  await expect(page).toHaveURL(/\/belajar\/kelas\/8$/);

  await page.goto(`/belajar/bab/${draft.id}`);
  await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
});

test("waktu subbab habis, latihan dikumpulkan otomatis", async ({ page }) => {
  const id = await subchapterId(page, "Teorema Pythagoras");
  await newStudent(page);
  await page.clock.install();
  await page.goto(`/belajar/subbab/${id}`);
  await expect(page.getByText("Waktu: 10 menit")).toBeVisible();
  await button(page, "Mulai Latihan").click();
  await expect(page.getByRole("timer")).toBeVisible();
  await page.clock.fastForward("10:00");
  await expect(page).toHaveURL(/\/hasil$/);
});

test("tanpa pilihan mode, ulang dua kali, progres sesuai mode", async ({ page }) => {
  const stamp = Date.now();
  const hidden = await seedSubchapter(page, `Uji Sembunyi ${stamp}`);
  const shown = await seedSubchapter(page, `Uji Tampil ${stamp}`, { revealAnswers: true });
  await newStudent(page);
  await page.goto(`/belajar/subbab/${hidden.id}`);
  const main = page.getByRole("main");
  await expect(main.getByText(/Mode: Bertahap/)).toBeVisible();
  await expect(main.getByText("Tanpa batas waktu")).toBeVisible();
  await expect(main.getByRole("radio")).toHaveCount(0);
  await expect(main.getByRole("checkbox")).toHaveCount(0);

  await start(page, hidden.id, 5);
  await answer(page, 1);
  await answer(page, 2);
  await answer(page, 3, "salah satu");
  await submit(page);
  await expect(page.getByText("Benar 2 · Salah 3")).toBeVisible();
  for (let i = 0; i < 2; i++) {
    // Klik sebelum hydration diabaikan.
    await page.waitForLoadState("networkidle");
    await button(page, "Ulangi latihan").click();
    await expect(page.getByText("Soal 1 dari 5")).toBeVisible();
    await submit(page);
  }

  await start(page, shown.id, 5);
  await answer(page, 1, "salah satu");
  await submit(page);
  await page.goto("/progres");
  const review = page.getByRole("region", { name: "Perlu diulang" });
  await expect(review.getByRole("link", { name: "Lihat pembahasan" })).toHaveCount(1);
  await expect(review.getByRole("link", { name: "Latihan lagi" })).toHaveCount(1);
  await expect(
    page.getByRole("progressbar", {
      name: `Akurasi Uji Tampil ${stamp} › Uji Tampil ${stamp} sub`,
    }),
  ).toBeVisible();
});
