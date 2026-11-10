import { test, expect } from '@playwright/test'

test.use({ storageState: 'playwright/.auth/user.json' })
test.describe('待办模块 —— 收集箱', () => {
  test('创建待办并验证数据落库', async ({ page }) => {
    // 1. 进入待办列表
    await page.goto('/todos')

    const testTitle = `自动化测试任务-${Date.now()}`
    const inputLocator = page.getByPlaceholder('快速添加到收集箱...')

    // 2. ⬇️ 核心校验：监听前端发出的创建请求
    // 当点击回车时，前端会发送请求，我们拦截它并断言它成功了
    const responsePromise = page.waitForResponse(
      (response) =>
        response.url().includes('/api/v1/todos') && response.request().method() === 'POST',
    )

    // 3. 执行操作：输入并回车
    await inputLocator.fill(testTitle)
    await inputLocator.press('Enter')

    // 4. 等待刚才的请求返回
    const response = await responsePromise

    // 5. 断言 1：API 层面是否成功？
    expect(response.status()).toBe(200) // 确保 HTTP 状态码是 200
    const responseBody = await response.json()
    expect(responseBody.code).toBe(0) // 确保业务码是 0
    expect(responseBody.data.Title).toBe(testTitle) // 确保返回的数据标题是我们输入的
    expect(responseBody.data.ID).toBeGreaterThan(0) // 确保数据库分配了真实的 ID

    // 6. 断言 2：UI 层面是否更新？
    // 等待列表中出现这个任务，说明前端拿到了后端的数据并渲染了
    const taskLocator = page.locator(`text=${testTitle}`).first()
    await expect(taskLocator).toBeVisible()

    // 7. 点击进入详情页
    await taskLocator.click()
    await expect(page).toHaveURL(/.*\/todos\/\d+/) // 断言路由跳转到了详情页（带上了数字ID）

    // 8. 点击完成
    await page.getByRole('button', { name: /标记完成/ }).click()

    // 9. 断言：详情页的 UI 变成了已完成状态
    await expect(page.locator('text=✅ 已完成').first()).toBeVisible()
  })
})
