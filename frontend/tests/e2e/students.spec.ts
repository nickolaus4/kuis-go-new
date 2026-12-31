// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import { expect, test } from "./fixtures";

test("admin kelola siswa, siswa kelola akun", async ({ page, browser }) => {
  const email = `siswa${Date.now()}@mathsmp.test`;
  const student = await (await browser.newContext()).newPage();
  const registered = await student.request.post("/api/v1/auth/register", {
    data: {
      name: "Siswa Uji",
      email,
      password: "rahasia123",
      grade_level: 7,
      guardian_consent: true,
    },
  });
  expect(registered.status()).toBe(201);

  // Akun mandiri.
  await student.goto("/akun");
  await student.getByLabel("Kelas").selectOption("8");
  await student.getByRole("button", { name: "Simpan profil" }).click();
  await expect(student.locator("header")).toContainText("Kelas 8");
  await student.getByLabel("Kata sandi saat ini").fill("salah-sekali");
  await student.getByLabel("Kata sandi baru").fill("sandibaru123");
  await student.getByRole("button", { name: "Ganti kata sandi" }).click();
  await expect(student.getByLabel("Kata sandi saat ini")).toHaveAttribute("aria-invalid", "true");
  await student.goto("/belajar");
  await expect(
    student.getByRole("link", { name: /Kelas 8/ }).filter({ hasText: "Kelasmu" }),
  ).toBeVisible();

  const login = await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  expect(login.status()).toBe(200);
  const stats = (await (await page.request.get("/api/v1/admin/stats")).json()).data;
  await page.goto("/admin");
  const cards = {
    "Total siswa": stats.students_total,
    "Siswa aktif 7 hari": stats.students_active_7d,
    "Latihan 7 hari": stats.attempts_7d,
    "Bab terbit / draf": `${stats.chapters.published} / ${stats.chapters.draft}`,
    "Soal terbit / draf": `${stats.questions.published} / ${stats.questions.draft}`,
  };
  for (const [name, value] of Object.entries(cards)) {
    await expect(page.locator(`dt:text-is('${name}') + dd`)).toHaveText(String(value));
  }
  await page.goto("/admin/siswa");
  await page.getByLabel("Cari siswa").fill(email);
  await page.getByLabel("Cari siswa").press("Enter");
  await page.getByRole("listitem").filter({ hasText: email }).getByRole("link").click();

  await page.getByRole("button", { name: "Reset password" }).click();
  await page.getByRole("button", { name: "Ya, reset" }).click();
  const shown = page.getByTestId("temporary-password");
  await expect(shown).toHaveText(/^\S{12}$/);
  const password = await shown.innerText();
  await page.getByRole("button", { name: "Tutup", exact: true }).click();
  await expect(page.getByText(password)).toHaveCount(0);
  const relogin = await student.request.post("/api/v1/auth/login", {
    data: { email, password },
  });
  expect(relogin.status()).toBe(200);

  await page.getByRole("button", { name: "Nonaktifkan", exact: true }).click();
  await page.getByRole("button", { name: "Ya, nonaktifkan" }).click();
  await expect(page.getByText("Nonaktif", { exact: true }).filter({ visible: true })).toBeVisible();
  await student.goto("/progres");
  await expect(student).toHaveURL(/\/masuk/);
});
