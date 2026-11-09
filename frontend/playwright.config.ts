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
  },

  projects: [
    {
      name: 'setup',
      testMatch: /.*(setup|core-flow)\.ts/, 
    },
    {
      name: 'chromium',
      use: { 
        ...devices['Desktop Chrome'],
        storageState: 'playwright/.auth/user.json',
      },
      dependencies: ['setup'],
    },
  ],

  // ⬇️ 核心修改：用三元表达式，本地启动，CI 直接返回 undefined（不启动）
  webServer: process.env.CI ? undefined : [
    {
      command: 'cd ../backend && go run cmd/server/main.go',
      url: 'http://localhost:8080/api/v1/health',
      reuseExistingServer: true, // 本地如果手动起了，就复用
      timeout: 120 * 1000,
    },
    {
      command: 'pnpm run dev',
      url: 'http://localhost:3000',
      reuseExistingServer: true,
      timeout: 120 * 1000,
    },
  ],
});