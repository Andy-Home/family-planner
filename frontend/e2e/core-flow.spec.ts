import { test, expect } from '@playwright/test'
import fs from 'fs'
import path from 'path'

const authFile = 'playwright/.auth/user.json'

test('核心业务流程：创建家庭 -> 添加成员 -> 创建标签/分类', async ({ page }) => {
  // 把超时时间设长一点，避免因为网络慢挂掉
  test.setTimeout(60000)

  const suffix = Math.floor(Math.random() * 10000)
  const familyName = `测试家庭_${suffix}`
  const adminName = `Admin_${suffix}`
  const adminAccount = `admin_${suffix}`
  const childName = `Child_${suffix}`
  const childAccount = `child_${suffix}`
  const password = '12345678'

  // ==========================================
  // 1. 创建家庭
  // ==========================================
  await page.goto('/login')
  await page.getByRole('link', { name: '创建家庭' }).click()

  await page.getByRole('textbox', { name: '如：安迪家' }).fill(familyName)
  await page.getByRole('textbox', { name: '如：爸爸' }).fill(adminName)
  await page.getByRole('textbox', { name: '字母、数字、下划线' }).fill(adminAccount)
  await page.locator('input[type="password"]').fill(password)
  await page.getByRole('button', { name: '创建家庭' }).click()

  // 等待跳转，确保管理员登录成功
  await expect(page.getByRole('button', { name: `👤 ${adminName} ▼` })).toBeVisible()

  // ==========================================
  // 2. 添加成员
  // ==========================================
  await page.getByRole('button', { name: `👤 ${adminName} ▼` }).click()
  await page.getByRole('link', { name: '👥 用户管理' }).click()
  await page.getByRole('button', { name: '➕ 添加成员' }).click()

  await page.getByRole('textbox').first().fill(childAccount)
  await page.getByRole('combobox').selectOption('child')
  await page.getByRole('textbox').nth(1).fill(childName)
  await page.locator('input[type="password"]').fill(password)

  // 点击确认添加成员
  await page.getByRole('button', { name: '确认' }).click()

  // 确保列表里有这个孩子
  await expect(page.locator(`text=${childName}`).first()).toBeVisible()

  // ==========================================
  // 3. 创建标签
  // ==========================================
  await page.getByRole('link', { name: '🏠 首页' }).click()
  await page.getByRole('link', { name: /📝 待办事项/ }).click()

  // ⚠️ 加上 force: true 穿透 Toast 遮挡
  await page.getByRole('link', { name: '🏷️ 标签' }).click({ force: true })

  // 等待页面加载出“新建标签”按钮
  await expect(page.getByRole('button', { name: '➕ 新建标签' })).toBeVisible()

  const tags = ['英语', '语文', '数学']
  for (const tag of tags) {
    await page.getByRole('button', { name: '➕ 新建标签' }).click()
    await page.getByPlaceholder('如：本周、紧急、长期').fill(tag)
    await page.getByRole('button', { name: '确认' }).click()
    // 每次建完，等列表出现新标签
    await expect(page.locator(`text=#${tag}`).first()).toBeVisible()
    // 确保 Toast 消失（如果它是基于时间的）
    await page.waitForTimeout(300)
  }

  // ==========================================
  // 4. 创建分类
  // ==========================================
  // 4. 创建分类
  await page.getByRole('link', { name: '🏠 首页' }).click()

  // 等待首页加载完毕（出现首页的某个特征元素）
  await expect(page.getByRole('link', { name: /📝 待办事项/ })).toBeVisible({ timeout: 10000 })

  await page.getByRole('link', { name: /📝 待办事项/ }).click()

  // 等待待办页加载完毕（出现“快速添加到收集箱”输入框）
  await expect(page.getByPlaceholder('快速添加到收集箱...')).toBeVisible({ timeout: 10000 })

  // ⬇️ 核心修复：直接通过路由跳转，绕过不稳定的菜单点击和前端状态刷新延迟
  await page.goto('/todos/categories')

  // 等待页面渲染完毕
  await expect(page).toHaveURL(/.*\/todos\/categories/, { timeout: 10000 })

  // 再等待“新建分类”按钮出现
  await expect(page.getByRole('button', { name: '➕ 新建分类' })).toBeVisible({ timeout: 10000 })

  const categories = ['学习', '运动']
  for (const cat of categories) {
    await page.getByRole('button', { name: '➕ 新建分类' }).click()
    await page.getByPlaceholder('如：作业、家务、运动').fill(cat)
    await page.getByRole('button', { name: '确认' }).click()
    // 等列表出现新分类
    await expect(page.locator(`text=${cat}`).first()).toBeVisible()
    await page.waitForTimeout(300)
  }

  if (process.env.CI) {
    // 确保目录存在
    const dir = path.dirname(authFile)
    if (!fs.existsSync(dir)) {
      fs.mkdirSync(dir, { recursive: true })
    }
    // 将当前登录状态（Admin_xxx）保存下来
    await page.context().storageState({ path: authFile })

    fs.writeFileSync(
      'playwright/.auth/test-data.json',
      JSON.stringify({
        childName: childName,
      }),
    )

    console.log(`✅ CI 环境初始化完成，Admin 账号：${adminAccount}`)
  }
})
