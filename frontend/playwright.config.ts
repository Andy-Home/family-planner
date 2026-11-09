/// <reference types="node" />
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: 1,
  reporter: 'html',

  use: {
    baseURL: 'http://localhost:3000',
    trace: 'on-first-retry',
    // ⚠️ 注意：这里不要写 storageState
  },

  projects: [
    // 1. 先跑 Setup
    {
      name: 'setup',
      testMatch: /.*(setup|core-flow)\.ts/,
    },

    // 2. 再跑业务测试，读取上面生成的状态
    {
      name: 'chromium',
      use: {
        ...devices['Desktop Chrome'],
        storageState: 'playwright/.auth/user.json', // ⬅️ 放在这里
      },
      dependencies: ['setup'], // ⬅️ 声明依赖
    },
  ],

  webServer: [
    {
      command: 'cd ../backend && go run cmd/server/main.go',
      url: 'http://localhost:8080/api/v1/health',
      reuseExistingServer: !process.env.CI,
      timeout: 120 * 1000,
    },
    {
      command: 'pnpm run dev',
      url: 'http://localhost:3000',
      reuseExistingServer: !process.env.CI,
      timeout: 120 * 1000,
    },
  ],
});