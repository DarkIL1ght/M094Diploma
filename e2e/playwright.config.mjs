import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: '.',
  outputDir: '../tmp/playwright',
  use: {
    baseURL: 'http://127.0.0.1:18081',
    viewport: { width: 1440, height: 900 },
  },
  webServer: {
    command: 'node ../web/serve.mjs 18081 ' + Number(process.env.M094_API_PORT || 8080),
    url: 'http://127.0.0.1:18081',
  },
});
