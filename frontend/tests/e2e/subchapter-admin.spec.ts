// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { admin, data } from "./practice.helpers";

const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const box = (page: Page, name: string) => page.getByRole("textbox", { name, exact: true });
type Item = { id: string; title: string };

const newChapter = async (page: Page, title: string) =>
  data<Item>(await page.request.post("/api/v1/admin/chapters", { data: { grade_id: 9, title } }));

async function fillQuestion(page: Page, text: string) {
  await box(page, "Teks soal").fill(text);
  for (const label of "ABCD") await box(page, `Opsi ${label}`).fill(`opsi ${label}`);
  await page.getByRole("radio", { name: "Kunci A" }).check();
  await box(page, "Pembahasan").fill("Penjelasan soal uji.");
}

test.beforeEach(async ({ page }) => admin(page));

test("urutan bab bisa diubah", async ({ page }) => {
  const stamp = Date.now();
  const first = await newChapter(page, `Urut A ${stamp}`);
  const second = await newChapter(page, `Urut B ${stamp}`);
  await page.goto("/admin/bab?kelas=9");
  await button(page, `Naikkan ${second.title}`).click();
  await button(page, "Simpan urutan").click();
  await expect(page.getByText("Urutan disimpan")).toBeVisible();
  const ids = (
    await data<Item[]>(await page.request.get("/api/v1/admin/chapters?grade_id=9"))
  ).map((c) => c.id);
  expect(ids.indexOf(second.id)).toBe(ids.indexOf(first.id) - 1);
  for (const { id } of [first, second]) await page.request.delete(`/api/v1/admin/chapters/${id}`);
});

test("pengaturan latihan dan tabel soal di subbab", async ({ page }) => {
  const chapter = await newChapter(page, `Uji Form ${Date.now()}`);
  await page.goto(`/admin/bab/${chapter.id}`);
  await page.getByRole("link", { name: "Tambah Subbab" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Tambah subbab" })).toBeVisible();
  await box(page, "Judul").fill("Subbab form");
  await box(page, "Ringkasan konsep").fill("Luas persegi adalah $L = s^2$.");

  const reveal = page.getByRole("checkbox", { name: /Tampilkan kunci jawaban/ });
  await expect(page.getByText(/Latihan hanya bisa dikerjakan/)).toBeVisible();
  await reveal.uncheck();
  await expect(page.getByText(/Siswa hanya melihat jumlah benar dan salah/)).toBeVisible();

  let posts = 0;
  page.on("request", (r) => {
    if (r.method() === "POST" && r.url().endsWith("/admin/subchapters")) posts++;
  });
  const minutes = page.getByLabel("Waktu latihan (menit)");
  await minutes.fill("181");
  await button(page, "Simpan draf").click();
  await expect(page.getByText("isi 0–180 menit")).toBeVisible();
  expect(posts).toBe(0);
  await minutes.fill("15");
  await button(page, "Simpan draf").click();
  await expect(page).toHaveURL(/\/admin\/subbab\/[0-9a-f-]{36}$/);
  const url = page.url();
  await page.reload();
  await expect(minutes).toHaveValue("15");
  await expect(reveal).not.toBeChecked();
  await expect(page.getByText("Belum ada soal")).toBeVisible();

  const id = url.split("/").pop()!;
  const subchapter = page.getByRole("combobox", { name: "Subbab", exact: true });
  const rows = page.locator("tbody tr");
  for (const [i, save] of ["Simpan & terbitkan", "Simpan draf"].entries()) {
    await page.getByRole("link", { name: "Tambah soal", exact: true }).click();
    await expect(subchapter).toHaveValue(id);
    await fillQuestion(page, `Soal tabel ${i + 1}`);
    await button(page, save).click();
    await expect(page).toHaveURL(url);
    await expect(rows).toHaveCount(i + 1);
  }
  await expect(
    rows.filter({ hasText: "Soal tabel 1" }).getByText("Terbit", { exact: true }),
  ).toBeVisible();
  const draft = rows.filter({ hasText: "Soal tabel 2" });
  await draft.getByRole("button", { name: "Terbitkan", exact: true }).click();
  await expect(draft.getByText("Terbit", { exact: true })).toBeVisible();
  await draft.getByRole("button", { name: "Arsipkan" }).click();
  await expect(draft).toHaveCount(0);
  await page.getByRole("combobox", { name: "Status", exact: true }).selectOption("archived");
  await expect(draft.getByRole("button", { name: "Pulihkan" })).toBeVisible();

  // `kembali` ke luar situs diabaikan.
  await page.goto(`/admin/soal/baru?subbab=${id}&kembali=//evil.com`);
  const { origin } = new URL(page.url());
  await expect(subchapter).toHaveValue(id);
  await fillQuestion(page, "Soal kembali");
  await button(page, "Simpan draf").click();
  await expect(page).toHaveURL(`${origin}/admin/soal`);
  await page.request.delete(`/api/v1/admin/chapters/${chapter.id}`);
});
