import { test as setup, expect } from '@playwright/test'
import fs from 'fs'
import path from 'path'

setup('本地登录并保存状态', async ({ page }) => {
  if (process.env.CI) return // CI 环境跳过，由 core-flow 负责

  // 1. 登录
  await page.goto('/login')
  await page.locator('input[type="text"]').fill('Andy')
  await page.locator('input[type="password"]').fill('12345678')
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL('/')

  // 2. 保存状态
  const authFile = 'playwright/.auth/user.json'
  const dir = path.dirname(authFile)
  if (!fs.existsSync(dir)) fs.mkdirSync(dir, { recursive: true })
  await page.context().storageState({ path: authFile })

  // 3. ⬇️ 关键：写入本地的 test-data.json
  fs.writeFileSync(
    'playwright/.auth/test-data.json',
    JSON.stringify({
      childName: '可乐',
      categoryName: '学习',
      tagName: '语文',
    }),
  )
})
