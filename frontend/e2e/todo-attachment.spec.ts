import { test, expect } from '@playwright/test'
import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)

test('待办附件：上传、排序与删除', async ({ page }) => {
  test.setTimeout(60000)

  const taskTitle = `上传测试_${Date.now()}`

  // 1. 动态生成测试用的图片文件（防止在 CI 环境报错）
  const testImgPath1 = path.join(__dirname, 'test-img-1.png')
  const testImgPath2 = path.join(__dirname, 'test-img-2.png')
  // 一个极小的 1x1 透明 PNG 的 Base64
  const base64Img =
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII='
  fs.writeFileSync(testImgPath1, Buffer.from(base64Img, 'base64'))
  fs.writeFileSync(testImgPath2, Buffer.from(base64Img, 'base64'))

  // 2. 登录（如果在 CI 中应该复用 storageState，但为了独立这里直接写）
  await page.goto('/login')
  await page.locator('input[type="text"]').fill('Andy')
  await page.locator('input[type="password"]').fill('12345678')
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL('/')

  // 3. 新建待办
  await page.getByRole('link', { name: /📝 待办事项/ }).click()
  await page.getByRole('button', { name: '➕ 详细添加' }).click()
  await page.getByPlaceholder('准备做点什么？').fill(taskTitle)
  await page.getByPlaceholder('补充说明（可选）').fill('测试附件上传功能')

  await page.getByRole('button', { name: '📅 请选择日期 ▼' }).click()
  await page.getByRole('button', { name: '今天' }).click()

  // 优先级选第 2 个（紧急不重要）
  await page.getByRole('combobox').first().selectOption({ index: 2 })

  await page.getByRole('button', { name: '保存待办' }).click()

  // ⚠️ 断言：保存成功
  const taskLocator = page.locator(`text=${taskTitle}`).first()
  await expect(taskLocator).toBeVisible()

  // 4. 进入待办详情页
  await taskLocator.click()

  // 5. 进入编辑模式上传附件
  await page.getByRole('button', { name: '✏️ 编辑' }).click()

  // 上传两张图片
  const fileInput = page.locator('input[type="file"]')

  await page.getByRole('button', { name: '+ 上传' }).click()
  await fileInput.setInputFiles(testImgPath1)
  await expect(page.locator('text=test-img-1.png').or(page.locator('img')).first()).toBeVisible()
  await page.waitForTimeout(500) // 等待上传请求完成

  await page.getByRole('button', { name: '+ 上传' }).click()
  await fileInput.setInputFiles(testImgPath2)
  await expect(page.locator('text=test-img-2.png').or(page.locator('img')).nth(1)).toBeVisible()
  await page.waitForTimeout(500)

  // ⚠️ 断言：页面上生成了缩略图
  await expect(page.locator('img[alt="test-img-1.png"]')).toBeVisible()
  await expect(page.locator('img[alt="test-img-2.png"]')).toBeVisible()

  // 6. 删除第一张图片（处理原生 confirm 弹窗）
  page.once('dialog', (dialog) => dialog.accept())
  // 找到包含第一张图片名的卡片，点它的删除按钮
  await page
    .locator('.group', { hasText: 'test-img-1.png' })
    .first()
    .getByRole('button', { name: '🗑️' })
    .click({ force: true })

  // ⚠️ 断言：第一张图片被删除了
  await expect(page.locator('img[alt="test-img-1.png"]')).toHaveCount(0)
  await expect(page.locator('img[alt="test-img-2.png"]')).toBeVisible()

  // 7. 保存待办
  await page.getByRole('button', { name: '保存待办' }).click()

  // 8. 完成待办
  await page.getByRole('button', { name: '✓ 标记完成' }).click()
  await expect(page.locator('text=✅ 已完成').first()).toBeVisible()

  // 清理临时文件
  fs.unlinkSync(testImgPath1)
  fs.unlinkSync(testImgPath2)
})
