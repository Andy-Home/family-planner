/// <reference types="node" />
import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: [['html', { open: 'never' }]], // CI 环境不要自动打开网页
  use: {
    baseURL: 'http://localhost:3000',
    trace: 'on-first-retry',
    // ⬇️ 每个操作延迟 1000 毫秒（1秒）
    launchOptions: {
      slowMo: 1000,
    },
  },
  projects: [
    // 1. 运行 setup 项目（登录）
    { name: 'setup', testMatch: /.*(setup|core-flow)\.ts/, },
    
    // 2. 运行所有正式测试，并依赖 setup
    {
      name: 'chromium',
      use: { 
        ...devices['Desktop Chrome'],
        storageState: 'playwright/.auth/user.json',
      },
      dependencies: ['setup'],
      testIgnore: /.*(setup|core-flow)\.ts/,
    },
  ],
  // ⬇️ 自动启动前后端服务
  // webServer: [
  //   {
  //     command: 'cd ../backend && go run cmd/server/main.go',
  //     url: 'http://localhost:8080/api/v1/health',
  //     reuseExistingServer: !process.env.CI,
  //     timeout: 120 * 1000,
  //     stdout: 'pipe',
  //     stderr: 'pipe',
  //   },
  //   {
  //     command: 'pnpm run dev',
  //     url: 'http://localhost:3000',
  //     reuseExistingServer: !process.env.CI,
  //     timeout: 120 * 1000,
  //     stdout: 'pipe',
  //     stderr: 'pipe',
  //   },
  // ],
});