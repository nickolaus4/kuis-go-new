// Butuh stack berjalan + data `manage seed dev`. Tiap test membuat bab & siswa sendiri.
import { expect, test } from "./fixtures";
import {
  admin,
  answer,
  data,
  jump,
  newStudent,
  option,
  seedSubchapter,
  start,
  submit,
} from "./practice.helpers";

let sub = { chapterId: "", id: "" };
let title = "";

test.beforeEach(async ({ page }) => {
  title = `Uji Latihan ${Date.now()}`;
  sub = await seedSubchapter(page, title);
  await newStudent(page);
});

test.afterEach(async ({ page }) => {
  await admin(page);
  await page.request.patch(`/api/v1/admin/chapters/${sub.chapterId}/publish`, {
    data: { is_published: false },
  });
});

/** Subbab berwaktu 8 menit, dikerjakan siswa baru. */
async function timed(page: Parameters<typeof newStudent>[0]) {
  const { id } = await seedSubchapter(page, `Uji Waktu ${Date.now()}`, { timeLimitMinutes: 8 });
  await newStudent(page);
  return id;
}

test("player: pulih setelah reload, gagal simpan, kumpulkan", async ({ page }) => {
  const url = await start(page, sub.id, 5);
  // Opsi dari server nonaktif sampai hydration, agar tidak tercentang tanpa tersimpan.
  const radios = (await (await page.request.get(url)).text()).match(/<input[^>]*type="radio"[^>]*>/g);
  expect(radios).toHaveLength(4);
  for (const radio of radios!) expect(radio).toContain("disabled");
  for (const n of [1, 2, 3]) await answer(page, n);
  await page.reload();
  await expect(page.getByRole("button", { name: /terjawab/ })).toHaveCount(3);
  await expect(option(page, "benar")).toBeChecked();
  await jump(page, 5);
  await expect(page.getByText("Soal 5 dari 5")).toBeVisible();

  await page.goto(`/belajar/subbab/${sub.id}`);
  await page.getByRole("link", { name: "Lanjutkan" }).click();
  await expect(page).toHaveURL(url);

  await page.route("**/answers/**", (route) => route.abort());
  await jump(page, 1);
  await option(page, "salah satu").check();
  await expect(page.getByText("Gagal menyimpan")).toBeVisible({ timeout: 10_000 });
  await page.unroute("**/answers/**");
  await page.getByRole("button", { name: "Coba lagi" }).click();
  await expect(page.getByText("Tersimpan")).toBeVisible();

  await page.getByRole("button", { name: "Kumpulkan", exact: true }).click();
  await expect(page.getByRole("dialog")).toContainText("2 soal belum dijawab");
  await page.getByRole("button", { name: "Ya, kumpulkan" }).click();
  await expect(page).toHaveURL(/\/hasil$/);
  await page.goto(url);
  await expect(page).toHaveURL(/\/hasil$/);

  await newStudent(page);
  await page.goto(url);
  await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
});

test("timer habis mengumpulkan otomatis", async ({ page }) => {
  await page.clock.install();
  await start(page, await timed(page), 5);
  await expect(page.getByRole("timer")).toBeVisible();
  let submits = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/submit")) submits++;
  });
  await page.clock.fastForward("08:00");
  await expect(page).toHaveURL(/\/hasil$/);
  expect(submits).toBe(1);
});

test("hasil, pembahasan, ulangi, dan progres", async ({ page }) => {
  await page.goto("/progres");
  await expect(page.getByText("Belum ada latihan")).toBeVisible();
  await expect(page.getByRole("region", { name: "Belum dicoba" })).toContainText(title);

  const url = await start(page, sub.id, 5);
  await page.goto(`${url}/hasil`);
  await expect(page).toHaveURL(url);
  // UI hanya menawarkan kelipatan 5, jadi attempt 6 soal dibuat lewat API.
  const attempt = await data<{ id: string }>(
    await page.request.post("/api/v1/attempts", {
      data: { subchapter_id: sub.id, question_count: 6 },
    }),
  );
  await page.goto(`/latihan/${attempt.id}`);
  for (const n of [1, 2, 3, 4, 5]) await answer(page, n);
  await answer(page, 6, "salah satu");
  await submit(page);

  await expect(page.getByText("5 dari 6 benar")).toBeVisible();
  await expect(page.getByText("83", { exact: true })).toBeVisible();
  await expect(page.getByText("Benar 5 · Salah 1")).toBeVisible();
  await expect(page.getByRole("main").locator("details")).toHaveCount(0);
  await expect(page.getByText("Jawabanmu")).toHaveCount(0);

  await page.waitForLoadState("networkidle");
  const retry = page.waitForRequest(
    (r) => r.method() === "POST" && r.url().endsWith("/api/v1/attempts"),
  );
  await page.getByRole("button", { name: "Ulangi latihan" }).click();
  expect((await retry).postDataJSON()).toMatchObject({
    subchapter_id: sub.id,
    question_count: 6,
  });
  await expect(page.getByText("Soal 1 dari 6")).toBeVisible();

  await page.goto("/progres");
  await expect(page.getByRole("main")).toContainText("Terbaik 83 · Terakhir 83");
  await expect(page.getByRole("region", { name: "Perlu diulang" })).toHaveCount(0);
  await expect(page.getByRole("region", { name: "Riwayat terbaru" })).toContainText(
    /\d{1,2} \w{3} \d{4}, \d{2}\.\d{2}/,
  );

  await page.goto(`/belajar/subbab/${sub.id}`);
  await page.getByRole("link", { name: "Lanjutkan" }).click();
  for (const n of [1, 2, 3]) await answer(page, n);
  for (const n of [4, 5, 6]) await answer(page, n, "salah satu");
  await submit(page);
  await page.goto("/progres");
  await expect(page.getByRole("main")).toContainText("Terbaik 83 · Terakhir 50");
  await expect(page.getByRole("main")).toContainText("Akurasi 66,67%");
  await expect(
    page.getByRole("region", { name: "Perlu diulang" }).getByRole("link", { name: "Latihan lagi" }),
  ).toHaveAttribute("href", `/belajar/subbab/${sub.id}`);
  await page.goto("/belajar/kelas/9");
  await expect(page.getByRole("link").filter({ hasText: title })).toContainText("1/1 subbab dicoba");
});

test("kunci ditampilkan: pembahasan dan hanya sekali kerja", async ({ page }) => {
  const shown = await seedSubchapter(page, `Uji Kunci ${Date.now()}`, { revealAnswers: true });
  await newStudent(page);
  await start(page, shown.id, 5);
  await answer(page, 1, "salah satu");
  await submit(page);
  const items = page.getByRole("main").locator("details");
  await expect(items.first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Ulangi latihan" })).toHaveCount(0);
  const result = new URL(page.url()).pathname;
  await page.goto(`/belajar/subbab/${shown.id}`);
  await expect(page.getByText("Kamu sudah mengerjakan latihan ini")).toBeVisible();
  await expect(page.getByRole("link", { name: "Lihat hasil & pembahasan" })).toHaveAttribute("href", result);
  await expect(page.getByRole("button", { name: "Mulai Latihan" })).toHaveCount(0);
  const again = await page.request.post("/api/v1/attempts", { data: { subchapter_id: shown.id } });
  expect(again.status()).toBe(409);
});

test("360 px: opsi ≥ 44 px dan tanpa geser horizontal", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await start(page, sub.id, 5);
  const box = await page.locator("label").filter({ hasText: "benar" }).boundingBox();
  expect(box!.height).toBeGreaterThanOrEqual(44);
  expect(box!.width).toBeGreaterThanOrEqual(300);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
    true,
  );
});

test("keyboard, offline, dan kumpulkan manual setelah auto-submit gagal", async ({
  page,
  context,
}) => {
  await page.clock.install();
  await start(page, await timed(page), 5);
  // Ulangi sampai hydration selesai dan listener terpasang.
  await expect(async () => {
    await page.keyboard.press("b");
    await expect(page.getByRole("radio").nth(1)).toBeChecked({ timeout: 500 });
  }).toPass();
  await page.keyboard.press("1");
  await expect(page.getByRole("radio").nth(0)).toBeChecked();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByText("Soal 2 dari 5")).toBeVisible();
  await context.setOffline(true);
  await expect(page.getByText(/Koneksi terputus/)).toBeVisible();
  await context.setOffline(false);
  await expect(page.getByText(/Koneksi terputus/)).toBeHidden();

  await page.route("**/answers/**", (route) => route.abort());
  await page.route("**/submit", (route) => route.abort());
  await page.keyboard.press("1");
  await page.clock.fastForward("08:00");
  for (let i = 0; i < 4; i++) await page.clock.runFor(5_000);
  await expect(page.getByText(/Belum bisa mengumpulkan/)).toBeVisible();
  await page.unroute("**/submit");
  await page.getByRole("button", { name: "Kumpulkan", exact: true }).click();
  await page.getByRole("button", { name: "Ya, kumpulkan" }).click();
  await page.clock.runFor(5_000);
  await expect(page).toHaveURL(/\/hasil$/);
});
