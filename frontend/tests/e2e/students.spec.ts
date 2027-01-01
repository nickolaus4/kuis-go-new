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
  await expect(student.getByTestId("user-menu")).toContainText("Kelas 8");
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
    "Subbab terbit / draf": `${stats.subchapters.published} / ${stats.subchapters.draft}`,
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

test("admin menambah siswa", async ({ page, browser }) => {
  await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  const email = `baru${Date.now()}@mathsmp.test`;
  const fill = async () => {
    await page.goto("/admin/siswa");
    await page.getByRole("link", { name: "Tambah Siswa" }).click();
    await page.getByLabel("Nama lengkap").fill("Siswa Baru");
    await page.getByLabel("Email").fill(email);
    await page.getByRole("group", { name: "Kelas" }).getByText("Kelas 8").click();
  };
  const save = page.getByRole("button", { name: "Simpan siswa" });

  await fill();
  let posts = 0;
  page.on("request", (r) => {
    if (r.method() === "POST" && r.url().endsWith("/admin/students")) posts++;
  });
  await save.click();
  await expect(page.getByText("Persetujuan orang tua/wali wajib dicentang")).toBeVisible();
  expect(posts).toBe(0);

  await page.locator("#guardianConsent").check();
  await save.click();
  const shown = page.getByTestId("temporary-password");
  await expect(shown).toHaveText(/^\S{12}$/);
  const password = await shown.innerText();
  await page.getByRole("button", { name: "Tutup", exact: true }).click();
  await expect(page.getByText(password)).toHaveCount(0);
  const context = await browser.newContext();
  const login = await context.request.post("/api/v1/auth/login", { data: { email, password } });
  expect(login.status()).toBe(200);
  const student = await context.newPage();
  await student.setViewportSize({ width: 1280, height: 800 });
  await student.goto("/belajar");
  await expect(student.getByRole("complementary", { name: "Sidebar siswa" })).toContainText("Kelas 8");

  await fill();
  await page.locator("#guardianConsent").check();
  await save.click();
  await expect(page.getByText("Email sudah terdaftar.")).toBeVisible();

  // Kata sandi diisi admin: tanpa modal, langsung ke detail siswa.
  const own = { email: `sandi-${email}`, password: "RahasiaKuat1" };
  await page.getByLabel("Email").fill(own.email);
  await page.getByLabel("Kata sandi awal (opsional)").fill(own.password);
  await save.click();
  await expect(page).toHaveURL(/\/admin\/siswa\/[0-9a-f-]{36}$/);
  // Dialog tertutup tetap ada di DOM, tanpa isi.
  await expect(shown.filter({ hasText: /\S/ })).toHaveCount(0);
  await expect(shown.filter({ visible: true })).toHaveCount(0);
  expect((await context.request.post("/api/v1/auth/login", { data: own })).status()).toBe(200);
  await context.close();
});