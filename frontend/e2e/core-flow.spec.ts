import { test, expect } from '@playwright/test'
import fs from 'fs'
import path from 'path'

const authDir = 'playwright/.auth'
const authFile = `${authDir}/user.json`
const childAuthFile = `${authDir}/child.json`
const testDataFile = `${authDir}/test-data.json`

/** 本地开发：登录态在 24h 内则跳过重新创建（CI 永远重建） */
function isAuthFresh(): boolean {
  if (process.env.CI) return false
  const files = [authFile, childAuthFile, testDataFile]
  return files.every((f) => {
    if (!fs.existsSync(f)) return false
    const ageHours = (Date.now() - fs.statSync(f).mtimeMs) / 1000 / 3600
    return ageHours < 24
  })
}

test('核心业务流程：创建家庭 -> 添加成员 -> 创建标签/分类', async ({ page }) => {
  test.setTimeout(60000)

  // ===== 本地缓存：登录态新鲜就跳过（CI 不走这里）=====
  if (isAuthFresh()) {
    test.skip(true, '登录态在 24h 内，跳过初始化（想强制重建：rm -rf playwright/.auth）')
    return
  }

  const suffix = Math.floor(Math.random() * 10000)
  const familyName = `测试家庭_${suffix}`
  const adminName = `Admin_${suffix}`
  const adminAccount = `admin_${suffix}`
  const childName = `Child_${suffix}`
  const childAccount = `child_${suffix}`
  const password = '12345678'

  // ===== 1. 创建家庭 =====
  await page.goto('/login')
  await page.getByRole('link', { name: '创建家庭' }).click()

  await page.getByRole('textbox', { name: '如：安迪家' }).fill(familyName)
  await page.getByRole('textbox', { name: '如：爸爸' }).fill(adminName)
  await page.getByRole('textbox', { name: '字母、数字、下划线' }).fill(adminAccount)
  await page.locator('input[type="password"]').fill(password)
  await page.getByRole('button', { name: '创建家庭' }).click()

  await expect(page.getByRole('button', { name: `👤 ${adminName} ▼` })).toBeVisible()

  // ===== 2. 添加孩子 =====
  await page.getByRole('button', { name: `👤 ${adminName} ▼` }).click()
  await page.getByRole('link', { name: '👥 用户管理' }).click()
  await page.getByRole('button', { name: '➕ 添加成员' }).click()

  await page.getByRole('textbox').first().fill(childAccount)
  await page.getByRole('combobox').selectOption('child')
  await page.getByRole('textbox').nth(1).fill(childName)
  await page.locator('input[type="password"]').fill(password)
  await page.getByRole('button', { name: '确认' }).click()

  await expect(page.locator(`text=${childName}`).first()).toBeVisible()

  // ===== 3. 创建标签 =====
  await page.getByRole('link', { name: '🏠 首页' }).click()
  await page.getByRole('link', { name: /📝 待办事项/ }).click()
  await page.getByRole('link', { name: '🏷️ 标签' }).click({ force: true })

  await expect(page.getByRole('button', { name: '➕ 新建标签' })).toBeVisible()

  const tags = ['英语', '语文', '数学']
  for (const tag of tags) {
    await page.getByRole('button', { name: '➕ 新建标签' }).click()
    await page.getByPlaceholder('如：本周、紧急、长期').fill(tag)
    await page.getByRole('button', { name: '确认' }).click()
    await expect(page.locator(`text=#${tag}`).first()).toBeVisible()
    await page.waitForTimeout(300)
  }

  // ===== 4. 创建分类 =====
  await page.getByRole('link', { name: '🏠 首页' }).click()
  await expect(page.getByRole('link', { name: /📝 待办事项/ })).toBeVisible({ timeout: 10000 })
  await page.getByRole('link', { name: /📝 待办事项/ }).click()
  await expect(page.getByPlaceholder('快速添加到收集箱...')).toBeVisible({ timeout: 10000 })

  await page.goto('/todos/categories')
  await expect(page).toHaveURL(/.*\/todos\/categories/, { timeout: 10000 })
  await expect(page.getByRole('button', { name: '➕ 新建分类' })).toBeVisible({ timeout: 10000 })

  const categories = ['学习', '运动']
  for (const cat of categories) {
    await page.getByRole('button', { name: '➕ 新建分类' }).click()
    await page.getByPlaceholder('如：作业、家务、运动').fill(cat)
    await page.getByRole('button', { name: '确认' }).click()
    await expect(page.locator(`text=${cat}`).first()).toBeVisible()
    await page.waitForTimeout(300)
  }

  // ===== 5. 保存家长登录态（本地 + CI 都执行）=====
  if (!fs.existsSync(authDir)) fs.mkdirSync(authDir, { recursive: true })
  await page.context().storageState({ path: authFile })

  // ===== 6. 切换到孩子登录，保存孩子登录态 =====
  await page.context().clearCookies()
  await page.evaluate(() => localStorage.clear())

  await page.goto('/login')
  await page.locator('input[type="text"]').fill(childAccount)
  await page.locator('input[type="password"]').fill(password)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByPlaceholder('快速添加到收集箱...')).toBeVisible({ timeout: 10000 })

  await page.context().storageState({ path: childAuthFile })

  // ===== 7. 写入 test-data.json（本地 + CI 都执行）=====
  fs.writeFileSync(
    testDataFile,
    JSON.stringify({
      childName, // 展示名：Child_xxx（下拉、断言用）
      childUsername: childAccount, // 登录名：child_xxx（如需重新登录用）
      childPassword: password,
      adminName,
      adminAccount,
      familyName,
      categoryName: '学习', // todo-lifecycle 需要
      tagName: '语文', // todo-lifecycle 需要
    }),
  )

  console.log(
    `✅ ${process.env.CI ? 'CI' : '本地'} 初始化完成 → 家长: ${adminAccount}, 孩子: ${childAccount}`,
  )
})
