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

  await test.step("admin membuat dan menerbitkan bab serta soal", async () => {
    await page.goto("/admin/masuk");
    await page.getByLabel("Email").fill("admin@mathsmp.test");
    await page.getByLabel("Kata sandi", { exact: true }).fill("AdminDev123!");
    await button(page, "Masuk").click();
    await expect(page).not.toHaveURL(/masuk/);

    await page.goto("/admin/bab/baru");
    await box(page, "Judul").fill(title);
    await box(page, "Ringkasan konsep").fill("Luas persegi $L = s^2$.");
    await box(page, "Link atau ID video YouTube").fill("https://youtu.be/dQw4w9WgXcQ");
    await button(page, "Simpan & terbitkan").click();
    await expect(page).toHaveURL(/\/admin\/bab\?kelas=7/);

    for (const difficulty of ["EASY", "MEDIUM", "HOTS"]) {
      await page.goto("/admin/soal/baru");
      await page.getByRole("combobox", { name: "Bab" }).selectOption({ label: title });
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
      await expect(page).toHaveURL(/\/admin\/soal$/);
    }
    await button(page, "Keluar").click();
    await expect(page).toHaveURL(/\/admin\/masuk/);
  });

  let chapterPath = "";
  await test.step("siswa daftar, menonton, dan mendapat skor 67", async () => {
    await page.goto("/daftar");
    await page.getByLabel("Nama lengkap").fill("Siswa Alur");
    await page.getByLabel("Email").fill(`alur-${Date.now()}@mathsmp.test`);
    await page.getByText("Kelas 7", { exact: true }).click();
    await page.getByLabel("Kata sandi", { exact: true }).fill("SiswaDev123");
    await page.getByLabel("Ulangi kata sandi", { exact: true }).fill("SiswaDev123");
    await page.locator("#guardianConsent").check();
    await button(page, "Buat akun").click();
    await expect(page).not.toHaveURL(/daftar/);

    await page.goto("/belajar/kelas/7");
    await page.getByRole("link").filter({ hasText: title }).click();
    await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
    chapterPath = new URL(page.url()).pathname;
    await page.getByRole("button", { name: /Putar video/ }).click();
    await expect(page.getByRole("main").locator("iframe")).toBeVisible();

    await expect(page.getByRole("radio", { name: /Bertahap/ })).toBeChecked();
    await practice(page, ["benar", "benar", "keliru satu"]);
    await expect(page.getByText("67", { exact: true })).toBeVisible();
    await page
      .getByRole("group", { name: "Filter pembahasan" })
      .getByRole("button", { name: /^Salah/ })
      .click();
    await expect(page.getByText("Penjelasan soal HOTS.")).toBeVisible();
  });

  const review = page.getByRole("region", { name: "Perlu diulang" });
  await test.step("ulang sampai 100, bab keluar dari Perlu diulang", async () => {
    await page.goto("/progres");
    await expect(review).toContainText(title);
    await page.goto(chapterPath);
    await practice(page, ["benar", "benar", "benar"]);
    await expect(page.getByText("100", { exact: true })).toBeVisible();
    await page.goto("/progres");
    await expect(page.getByRole("heading", { level: 1, name: "Progres" })).toBeVisible();
    await expect(review.filter({ hasText: title })).toHaveCount(0);
  });

  await test.step("bab premium terkunci lalu dibuka admin", async () => {
    const context = await browser.newContext();
    const staff = await context.newPage();
    await admin(staff);
    await staff.goto(`/admin/bab/${chapterPath.split("/").pop()}`);
    await staff.getByRole("checkbox", { name: "Bab premium" }).check();
    await button(staff, "Simpan").click();
    await expect(staff).toHaveURL(/\/admin\/bab\?kelas=7/);

    await page.goto(chapterPath);
    await expect(page.getByRole("link", { name: "Buka akses Premium" })).toBeVisible();
    await expect(button(page, "Mulai Latihan")).toHaveCount(0);

    const { user } = await data<{ user: { id: string } }>(
      await page.request.get("/api/v1/auth/me"),
    );
    await staff.goto(`/admin/siswa/${user.id}`);
    await staff.getByRole("combobox", { name: "Durasi" }).selectOption("1");
    await button(staff, "Aktifkan Premium").click();
    await expect(button(staff, "Cabut")).toBeVisible();

    await page.goto(chapterPath);
    await button(page, "Mulai Latihan").click();
    await expect(page.getByText("Soal 1 dari 3")).toBeVisible();
    // Arsipkan: spec lain menghitung bab Kelas 7 dari seed.
    expect(
      (
        await staff.request.delete(`/api/v1/admin/chapters/${chapterPath.split("/").pop()}`)
      ).status(),
    ).toBe(204);
    await context.close();
  });
});
