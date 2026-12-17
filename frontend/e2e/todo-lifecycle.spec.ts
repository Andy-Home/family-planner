import { test, expect } from '@playwright/test'
import fs from 'fs'

test.use({ storageState: 'playwright/.auth/user.json' })

test('待办完整生命周期：新建 -> 查看 -> 完成 -> 放弃 -> 恢复 -> 删除', async ({ page }) => {
  // 因为超时时间可能不够，放宽限制
  test.setTimeout(60000)

  const testData = JSON.parse(fs.readFileSync('playwright/.auth/test-data.json', 'utf-8'))
  const childName = testData.childName

  const taskTitle = `语文_${Date.now()}`
  const taskDesc = '许多同学将“以”的最后一笔写成捺，最后一笔应是点'

  // 1. 进入待办事项
  await page.goto('/todos')
  await page.getByRole('button', { name: '➕ 详细添加' }).click()

  // 2. 填写表单
  // ⚠️ 因为你的 placeholder 是 "准备做点什么？"
  await page.getByPlaceholder('准备做点什么？').fill(taskTitle)
  await page.getByPlaceholder('补充说明（可选）').fill(taskDesc)

  // 3. 选择优先级（点击下拉，选重要且紧急）
  await page.getByRole('button', { name: '不重要不紧急' }).click()
  await page.getByRole('button', { name: '重要且紧急' }).click()

  // 4. 直接定位到第 2 个下拉框，然后选中对应的 label
  await page.getByRole('combobox').nth(1).selectOption({ label: childName })

  // 5. 选择截止日期开始日期
  await page.getByTestId('start-date').click()
  await page.getByRole('button', { name: '今天' }).filter({ visible: true }).last().click()
  await page.getByTestId('due-date').click()
  await page.getByRole('button', { name: '今天' }).filter({ visible: true }).last().click()

  // 6. 选择标签（#语文）
  await page.getByRole('button', { name: '#语文' }).click()

  // 7. 保存
  await page.getByRole('button', { name: '保存待办' }).click()

  // ⚠️ 断言 1：保存后应该回到列表页，并且能看到这个待办
  const taskRow = page.locator(`text=${taskTitle}`).first()
  await expect(taskRow).toBeVisible()

  // 8. 进入详情页
  await taskRow.click()

  // ⚠️ 断言 2：确认详情页渲染了标签、描述、标题
  await expect(page.getByRole('heading', { name: taskTitle })).toBeVisible()
  await expect(page.locator('text=#语文')).toBeVisible()
  await expect(page.locator(`text=${taskDesc}`)).toBeVisible()
  await expect(page.locator(`text=👤 ${childName}`)).toBeVisible()
  await expect(page.locator('text=学习')).toBeVisible() // 确保分类正确

  // 9. 测试完成与取消完成
  await page.getByRole('button', { name: '✓ 标记完成' }).click()
  await expect(page.locator('text=✅ 已完成').first()).toBeVisible()

  await page.getByRole('button', { name: '↩️ 取消完成' }).click()
  // 取消后，应该重新出现“标记完成”按钮
  await expect(page.getByRole('button', { name: '✓ 标记完成' })).toBeVisible()

  // 10. 测试放弃与恢复（包含原生弹窗处理）
  // 监听并自动确认原生 confirm 弹窗
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: '🚫 放弃' }).click()

  // 断言：出现已放弃状态
  await expect(page.locator('text=🚫 已放弃').first()).toBeVisible()

  // 恢复
  await page.getByRole('button', { name: '↩️ 恢复' }).click()
  await expect(page.getByRole('button', { name: '🚫 放弃' })).toBeVisible()

  // 11. 删除待办
  page.once('dialog', (dialog) => dialog.accept())
  await page.getByRole('button', { name: '🗑️ 删除' }).click()

  // ⚠️ 断言 3：删除后，URL 应该回到列表页，且列表中不再有该待办
  await expect(page).toHaveURL('/todos')
  await expect(page.locator(`text=${taskTitle}`)).toHaveCount(0)
})
