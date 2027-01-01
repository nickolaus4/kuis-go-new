// Butuh stack berjalan + data `manage seed dev`.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";

const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);
const CHAPTER = "Teorema Pythagoras";
const select = (page: Page, name: string) => page.getByRole("combobox", { name, exact: true });

const box = (page: Page, name: string) => page.getByRole("textbox", { name, exact: true });
const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });

test.beforeEach(async ({ page }) => {
  await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  await page.goto("/admin/soal/baru");
  await select(page, "Subbab").selectOption({ label: CHAPTER });
  await page.getByRole("combobox", { name: "Tingkat" }).selectOption("HOTS");
});

test("buat soal bergambar, kunci, terbit, filter", async ({ page }) => {
  const stamp = Date.now();
  const text = `Uji soal ${stamp} $x^2$`;
  await box(page, "Teks soal").fill(text);
  await page
    .getByLabel("Berkas gambar")
    .setInputFiles({ name: "a.png", mimeType: "image/png", buffer: PNG });
  await expect(page.getByAltText("Gambar soal terpilih")).toBeVisible();
  for (const label of "ABCD") await box(page, `Opsi ${label}`).fill(label);

  let posts = 0;
  page.on("request", (r) => {
    if (r.method() === "POST" && r.url().endsWith("/admin/questions")) posts++;
  });
  await button(page, "Simpan draf").click();
  await expect(page.getByText("Pilih satu kunci jawaban")).toBeVisible();
  expect(posts).toBe(0);

  await page.getByRole("radio", { name: "Kunci C" }).check();
  await button(page, "Simpan draf").click();
  await expect(page).toHaveURL(/\/admin\/soal$/);
  // Soal baru berada di urutan akhir bab; cari agar tidak bergantung halaman.
  await page.goto(`/admin/soal?q=${stamp}`);
  const row = page.getByRole("row").filter({ hasText: text });
  await expect(row).toContainText("Draf");
  await expect(row.getByRole("img", { name: "Ada gambar" })).toBeVisible();

  await row.getByRole("link", { name: "Edit" }).click();
  await expect(box(page, "Teks soal")).toHaveValue(text);
  await expect(page.getByRole("radio", { name: "Kunci C" })).toBeChecked();
  await button(page, "Simpan & terbitkan").click();
  await expect(page.getByText("pembahasan wajib diisi").first()).toBeVisible();
  await box(page, "Pembahasan").fill("Karena $x^2$.");
  await button(page, "Simpan & terbitkan").click();
  await expect(page).toHaveURL(/\/admin\/soal$/);
  await page.goto(`/admin/soal?q=${stamp}`);
  await expect(row).toContainText("Terbit");

  await page.getByRole("combobox", { name: "Tingkat" }).selectOption("HOTS");
  await expect(page).toHaveURL(/difficulty=HOTS/);
  await select(page, "Bab").selectOption({ label: "Geometri" });
  await expect(page).toHaveURL(/chapter_id=/);
  await select(page, "Subbab").selectOption({ label: CHAPTER });
  await expect(page).toHaveURL(/subchapter_id=/);
  await page.reload();
  await expect(page.getByRole("combobox", { name: "Tingkat" })).toHaveValue("HOTS");
  await expect(row).toBeVisible();
  for (const r of await page.locator("tbody tr").all()) {
    await expect(r).toContainText("HOTS");
    await expect(r).toContainText(CHAPTER);
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
    true,
  );
});

test("batas opsi, buat beruntun, validasi gambar", async ({ page }) => {
  await button(page, "Hapus opsi D").click();
  await button(page, "Hapus opsi C").click();
  await expect(button(page, "Hapus opsi A")).toBeDisabled();
  for (let i = 0; i < 3; i++) await button(page, "Tambah opsi").click();
  await expect(button(page, "Tambah opsi")).toBeDisabled();

  const file = page.getByLabel("Berkas gambar");
  let uploads = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/admin/media")) uploads++;
  });
  await file.setInputFiles({
    name: "big.png",
    mimeType: "image/png",
    buffer: Buffer.alloc(6 << 20),
  });
  await expect(page.getByText("Ukuran gambar maksimal 5 MB")).toBeVisible();
  expect(uploads).toBe(0);
  await file.setInputFiles({
    name: "teks.png",
    mimeType: "image/png",
    buffer: Buffer.from("halo"),
  });
  await expect(page.getByText("Format gambar tidak didukung")).toBeVisible();

  await box(page, "Teks soal").fill(`Beruntun ${Date.now()}`);
  for (const label of "ABCDE") await box(page, `Opsi ${label}`).fill(label);
  await page.getByRole("radio", { name: "Kunci A" }).check();
  await button(page, "Simpan & buat soal baru").click();
  await expect(box(page, "Teks soal")).toHaveValue("");
  await expect(page.getByRole("combobox", { name: "Tingkat" })).toHaveValue("HOTS");
  await expect(select(page, "Subbab")).not.toHaveValue("");
});

test("pratinjau langsung, error rumus, toolbar", async ({ page, isMobile }) => {
  if (isMobile) await page.setViewportSize({ width: 360, height: 800 });
  const preview = page.getByRole("region", { name: "Pratinjau" });
  const show = async (name: "Edit" | "Pratinjau") => {
    if (isMobile) await button(page, name).click();
  };
  const text = box(page, "Teks soal");

  await text.fill("$\\frac{3}{4}$");
  await show("Pratinjau");
  await expect(preview.locator("mfrac")).toHaveCount(1, { timeout: 1000 });
  await show("Edit");
  await expect(text).toHaveValue("$\\frac{3}{4}$");

  await text.fill("$\\frac{3}{$");
  await expect(page.getByText("Rumus bermasalah")).toBeVisible();
  await expect(button(page, "Simpan & terbitkan")).toBeDisabled();
  await text.fill("");
  await expect(button(page, "Simpan & terbitkan")).toBeEnabled();
  await page
    .getByRole("toolbar", { name: "Toolbar rumus: Teks soal" })
    .getByText("Pecahan")
    .click();
  await expect(text).toHaveValue("$\\frac{a}{b}$");

  await page
    .getByLabel("Berkas gambar")
    .setInputFiles({ name: "a.png", mimeType: "image/png", buffer: PNG });
  await page.getByLabel("Link video pembahasan").fill("https://youtu.be/dQw4w9WgXcQ");
  await show("Pratinjau");
  await expect(preview.locator('img[src^="/api/v1/media/"]')).toBeVisible();
  await expect(preview.getByRole("button", { name: /Putar video/ })).toBeVisible();
});
