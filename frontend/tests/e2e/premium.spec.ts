// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import { expect, test } from "./fixtures";
import { newStudent, seedSubchapter, start } from "./practice.helpers";

test("bab premium terkunci, dibuka admin, lalu dicabut", async ({ page, browser }) => {
  const title = `Bab Premium ${Date.now()}`;
  const staff = await (await browser.newContext()).newPage();
  const sub = await seedSubchapter(staff, title);

  // Toggle di form bab tersimpan dan tampil di daftar.
  await staff.goto(`/admin/subbab/${sub.id}`);
  await staff.getByRole("checkbox", { name: "Subbab premium" }).check();
  await staff.getByRole("button", { name: "Simpan", exact: true }).click();
  await expect(staff.getByText("Subbab disimpan")).toBeVisible();
  await staff.goto(`/admin/bab/${sub.chapterId}`);
  await expect(staff.getByRole("paragraph").filter({ hasText: title })).toContainText("Premium");

  await newStudent(page);
  const { user } = (await (await page.request.get("/api/v1/auth/me")).json()).data;

  await page.goto("/belajar/kelas/9");
  await expect(page.getByRole("link").filter({ hasText: title })).toContainText("🔒 Premium");
  await page.goto(`/belajar/subbab/${sub.id}`);
  await expect(page.getByRole("link", { name: "Buka akses Premium" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Mulai Latihan" })).toHaveCount(0);

  await staff.goto(`/admin/siswa/${user.id}`);
  await staff.getByRole("button", { name: "Aktifkan Premium" }).click();
  await expect(staff.getByRole("button", { name: "Cabut" })).toBeVisible();
  const status = await staff.getByText(/Premium aktif s\.d\./).innerText();

  await page.goto("/premium");
  // Saat streaming, salinan di <div hidden> sempat ada; tunggu sampai tinggal satu.
  await expect(page.getByTestId("premium-status")).toHaveCount(1);
  await expect(page.getByTestId("premium-status")).toHaveText(status);
  await start(page, sub.id, 5);

  await staff.getByRole("button", { name: "Cabut" }).click();
  await staff.getByRole("button", { name: "Ya, cabut" }).click();
  await expect(staff.getByText("Dicabut")).toBeVisible();

  await page.goto(`/belajar/subbab/${sub.id}`);
  await expect(page.getByRole("link", { name: "Buka akses Premium" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Mulai Latihan" })).toHaveCount(0);
});
