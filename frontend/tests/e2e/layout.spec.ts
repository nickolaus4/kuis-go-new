// Butuh stack berjalan + data `manage seed dev`.
import { expect, test } from "./fixtures";

test("panel admin pas di 360 px & 1280 px tanpa error konsol", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  const chapters = (await (await page.request.get("/api/v1/admin/chapters")).json()).data;
  const questions = (await (await page.request.get("/api/v1/admin/questions")).json()).data;

  for (const width of [360, 1280]) {
    await page.setViewportSize({ width, height: 800 });
    for (const path of [
      "/admin",
      "/admin/bab",
      "/admin/bab/baru",
      `/admin/bab/${chapters[0].id}`,
      "/admin/soal",
      "/admin/soal/baru",
      `/admin/soal/${questions[0].id}`,
    ]) {
      await page.goto(path);
      await page.waitForLoadState("networkidle");
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      );
      expect(overflow, `${path} @ ${width}px`).toBeLessThanOrEqual(0);
    }
  }
  expect(errors).toEqual([]);
});
