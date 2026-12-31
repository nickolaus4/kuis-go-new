import { defineConfig, devices } from "@playwright/test";

/**
 * E2E mengasumsikan seluruh stack sudah berjalan (infra + backend + frontend),
 * mis. lewat `make up` atau `make infra-up` + `make dev-backend` + `make dev-frontend`.
 */
export default defineConfig({
  testDir: "./tests/e2e",
  // Semua spec berbagi satu database development; paralel membuat urutan bab saling bertabrakan.
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    locale: "id-ID",
    timezoneId: "Asia/Jakarta",
  },
  projects: [
    { name: "chromium-desktop", use: { ...devices["Desktop Chrome"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
});
