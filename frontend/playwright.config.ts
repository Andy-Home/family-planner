/// <reference types="node" />
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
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
});