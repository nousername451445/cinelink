import { defineConfig } from "@playwright/test";
export default defineConfig({
  globalSetup: "./tests/setup.mjs",
  testDir: "tests/e2e",
  timeout: 120000,
  workers: 1,
  retries: 0,
  reporter: "list",
  use: {
    baseURL: "http://127.0.0.1:" + (process.env.FILM2GETHER_TEST_PORT || 17890),
    launchOptions: {
      executablePath: process.env.FILM2GETHER_BROWSER || undefined,
      args: [
        "--use-fake-device-for-media-stream",
        "--use-fake-ui-for-media-stream",
      ],
    },
  },
});
