import { test as setup, expect } from '@playwright/test'

setup('本地登录并保存状态', async ({ page }) => {
  // 如果是 CI 环境，直接跳过这一步，因为 core-flow 已经建好号了
  if (process.env.CI) {
    return
  }

  await page.goto('/login')
  await page.locator('input[type="text"]').fill('Andy')
  await page.locator('input[type="password"]').fill('12345678')
  await page.getByRole('button', { name: '登录' }).click()

  await expect(page).toHaveURL('/')

  // 保存本地状态
  await page.context().storageState({ path: 'playwright/.auth/user.json' })
})
