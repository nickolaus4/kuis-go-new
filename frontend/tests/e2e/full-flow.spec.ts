// Butuh stack berjalan + data `manage seed dev` (`make e2e-reset`).
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { admin, answer, data, submit } from "./practice.helpers";

const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);
const box = (page: Page, name: string) => page.getByRole("textbox", { name, exact: true });
const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });

async function practice(page: Page, answers: string[]) {
  await button(page, "Mulai Latihan").click();
  await expect(page.getByText("Soal 1 dari 3")).toBeVisible();
  for (const [i, text] of answers.entries()) await answer(page, i + 1, text);
  await submit(page);
}

test("alur lengkap: admin membuat bab, siswa berlatih, premium", async ({
  page,
  browser,
}, testInfo) => {
  test.setTimeout(180_000);
  const title = `Alur Lengkap ${testInfo.project.name} ${Date.now()}`;
  let chapterId = "";

  await test.step("admin membuat dan menerbitkan bab serta soal", async () => {
    await page.goto("/admin/masuk");
    await page.getByLabel("Email").fill("admin@mathsmp.test");
    await page.getByLabel("Kata sandi", { exact: true }).fill("AdminDev123!");
    await button(page, "Masuk").click();
    await expect(page).not.toHaveURL(/masuk/);

    await page.goto("/admin/bab/baru");
    await box(page, "Judul").fill(title);
    await button(page, "Simpan & terbitkan").click();
    await expect(page).toHaveURL(/\/admin\/bab\/[0-9a-f-]{36}$/);
    chapterId = page.url().split("/").pop()!;
    for (const name of ["A", "B"]) {
      await page.goto(`/admin/bab/${chapterId}`);
      await page.getByRole("link", { name: "Tambah Subbab" }).click();
      // Tunggu halaman baru; kalau tidak, "Judul" masih milik form bab.
      await expect(page.getByRole("heading", { level: 1, name: "Tambah subbab" })).toBeVisible();
      await box(page, "Judul").fill(`${title} ${name}`);
      await box(page, "Ringkasan konsep").fill("Luas persegi $L = s^2$.");
      await box(page, "Link atau ID video YouTube").fill("https://youtu.be/dQw4w9WgXcQ");
      if (name === "A") {
        await page.getByRole("checkbox", { name: /Tampilkan kunci jawaban/ }).uncheck();
      } else await page.getByLabel("Waktu latihan (menit)").fill("5");
      await button(page, "Simpan & terbitkan").click();
      await expect(page).toHaveURL(/\/admin\/subbab\/[0-9a-f-]{36}$/);
      const url = page.url();
      for (const difficulty of ["EASY", "MEDIUM", "HOTS"]) {
        await page.getByRole("link", { name: "Tambah soal", exact: true }).click();
        await page.getByRole("combobox", { name: "Tingkat" }).selectOption(difficulty);
        await box(page, "Teks soal").fill(`Soal ${difficulty} $x^2$`);
        const options = ["benar", "keliru satu", "keliru dua", "keliru tiga"];
        for (const [i, text] of options.entries()) await box(page, `Opsi ${"ABCD"[i]}`).fill(text);
        await page.getByRole("radio", { name: "Kunci A" }).check();
        await box(page, "Pembahasan").fill(`Penjelasan soal ${difficulty}.`);
        if (difficulty === "HOTS") {
          await page
            .getByLabel("Berkas gambar")
            .setInputFiles({ name: "a.png", mimeType: "image/png", buffer: PNG });
          await expect(page.getByAltText("Gambar soal terpilih")).toBeVisible();
        }
        await button(page, "Simpan & terbitkan").click();
        await expect(page).toHaveURL(url);
      }
    }

    for (const [move, first] of [["Naikkan", "B"], ["Turunkan", "A"]]) {
      await page.goto(`/admin/bab/${chapterId}`);
      await button(page, `${move} ${title} B`).click();
      const saved = page.waitForResponse((r) => r.url().endsWith("/subchapters/reorder"));
      await button(page, "Simpan urutan").click();
      expect((await saved).status()).toBe(204);
      const order = await data<{ title: string }[]>(
        await page.request.get(`/api/v1/admin/subchapters?chapter_id=${chapterId}`),
      );
      expect(order[0]?.title).toBe(`${title} ${first}`);
    }
  });

  const email = `alur-${Date.now()}@mathsmp.test`;
  let password = "";
  await test.step("admin menambah siswa", async () => {
    await page.goto("/admin/siswa/baru");
    await page.getByLabel("Nama lengkap").fill("Siswa Alur");
    await page.getByLabel("Email").fill(email);
    await page.getByRole("group", { name: "Kelas" }).getByText("Kelas 7").click();
    await page.locator("#guardianConsent").check();
    await button(page, "Simpan siswa").click();
    const shown = page.getByTestId("temporary-password");
    await expect(shown).toHaveText(/^\S{12}$/);
    password = await shown.innerText();
    await button(page, "Tutup").click();
    await button(page, "Keluar").click();
    await expect(page).toHaveURL(/\/admin\/masuk/);
  });

  let subPath = "";
  await test.step("siswa masuk, menonton, dan mendapat skor 67", async () => {
    await page.goto("/masuk");
    await page.getByLabel("Email").fill(email);
    await page.getByLabel("Kata sandi", { exact: true }).fill(password);
    await button(page, "Masuk").click();
    await expect(page).toHaveURL(/\/belajar$/);
    await page.getByRole("main").getByRole("link", { name: /Kelas 7/ }).click();
    await page.getByRole("link").filter({ hasText: title }).click();
    await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
    await page.getByRole("link", { name: "Mulai belajar" }).click();
    await expect(page).toHaveURL(/\/belajar\/subbab\//);
    subPath = new URL(page.url()).pathname;
    await page.getByRole("button", { name: /Putar video/ }).click();
    await expect(page.getByRole("main").locator("iframe")).toBeVisible();

    await expect(page.getByText(/Mode: Bertahap/)).toBeVisible();
    await practice(page, ["benar", "benar", "keliru satu"]);
    await expect(page.getByText("67", { exact: true })).toBeVisible();
    await expect(page.getByText("Benar 2 · Salah 1")).toBeVisible();
    await expect(page.getByText("Penjelasan soal")).toHaveCount(0);
    await expect(button(page, "Ulangi latihan")).toBeVisible();
  });

  const review = page.getByRole("region", { name: "Perlu diulang" });
  await test.step("ulang sampai 100, bab keluar dari Perlu diulang", async () => {
    await page.goto("/progres");
    await expect(review).toContainText(title);
    await page.goto(subPath);
    await practice(page, ["benar", "benar", "benar"]);
    await expect(page.getByText("100", { exact: true })).toBeVisible();
    await page.goto("/progres");
    await expect(page.getByRole("heading", { level: 1, name: "Progres" })).toBeVisible();
    await expect(review.filter({ hasText: title })).toHaveCount(0);
  });

  await test.step("subbab berikutnya: bertimer, pembahasan, sekali kerja", async () => {
    await page.goto(subPath);
    await page.getByRole("link", { name: `${title} B →` }).click();
    await expect(page.getByRole("heading", { level: 1, name: `${title} B` })).toBeVisible();
    const second = page.url();
    await button(page, "Mulai Latihan").click();
    await expect(page.getByRole("timer")).toBeVisible();
    for (const n of [1, 2, 3]) await answer(page, n);
    await submit(page);
    await expect(page.getByRole("main").locator("details").first()).toBeVisible();
    await expect(button(page, "Ulangi latihan")).toHaveCount(0);
    await page.goto(second);
    await expect(page.getByText("Kamu sudah mengerjakan latihan ini")).toBeVisible();
    await expect(button(page, "Mulai Latihan")).toHaveCount(0);
    await page.getByRole("link", { name: "Selesai bab ✓" }).click();
    await expect(page).toHaveURL(/\/belajar\/kelas\/7$/);
  });

  await test.step("subbab premium terkunci lalu dibuka admin", async () => {
    const context = await browser.newContext();
    const staff = await context.newPage();
    await admin(staff);
    await staff.goto(`/admin/subbab/${subPath.split("/").pop()}`);
    await staff.getByRole("checkbox", { name: "Subbab premium" }).check();
    await button(staff, "Simpan").click();
    await expect(staff.getByText("Subbab disimpan")).toBeVisible();

    await page.goto(subPath);
    await expect(page.getByRole("link", { name: "Buka akses Premium" })).toBeVisible();
    await expect(button(page, "Mulai Latihan")).toHaveCount(0);

    const { user } = await data<{ user: { id: string } }>(
      await page.request.get("/api/v1/auth/me"),
    );
    await staff.goto(`/admin/siswa/${user.id}`);
    await staff.getByRole("combobox", { name: "Durasi" }).selectOption("1");
    await button(staff, "Aktifkan Premium").click();
    await expect(button(staff, "Cabut")).toBeVisible();

    await page.goto(subPath);
    await button(page, "Mulai Latihan").click();
    await expect(page.getByText("Soal 1 dari 3")).toBeVisible();
    // Arsipkan: spec lain menghitung bab Kelas 7 dari seed.
    expect(
      (
        await staff.request.delete(`/api/v1/admin/chapters/${chapterId}`)
      ).status(),
    ).toBe(204);
    await context.close();
  });
});
