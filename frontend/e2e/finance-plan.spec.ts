import { test, expect } from '@playwright/test'

test.use({ storageState: 'playwright/.auth/user.json' })

const randInt = (min: number, max: number) => Math.floor(Math.random() * (max - min + 1)) + min

test('储蓄计划完整流程：新建账户 -> 新建计划 -> 存入 -> 取出', async ({ page }) => {
  test.setTimeout(60000)

  // ===== 1. 动态生成测试数据（保证层级关系） =====
  const accountName = `Plan账户_${Date.now()}`
  const planName = `TestPlan_${Date.now()}`

  // 初始金额：5000 ~ 20000
  const initialBalance = randInt(5000, 20000)
  // 存入金额：100 ~ (初始金额 - 100)
  const depositAmount = randInt(100, initialBalance - 100)
  // 取出金额：10 ~ (存入金额 - 10)
  const withdrawAmount = randInt(10, depositAmount - 10)
  // 目标金额：存入金额 + 1000 ~ 30000 (保证进度不会超过 100%)
  const targetAmount = randInt(depositAmount + 1000, 30000)

  // ===== 2. 计算预期结果 =====
  const unallocatedAfterDeposit = initialBalance - depositAmount
  const unallocatedFinal = unallocatedAfterDeposit + withdrawAmount

  const finalPlanAmount = depositAmount - withdrawAmount

  // 计算百分比（保留一位小数）
  const percentAfterDeposit = ((depositAmount / targetAmount) * 100).toFixed(1)
  const percentFinal = ((finalPlanAmount / targetAmount) * 100).toFixed(1)

  console.log(
    `[测试数据] 初始: ${initialBalance}, 存入: ${depositAmount}, 取出: ${withdrawAmount}, 目标: ${targetAmount}`,
  )

  // ===== 3. 进入家庭账本 =====
  await page.goto('/finance')

  // ===== 4. 新建账户 =====
  await page.getByRole('button', { name: '➕ 新建账户' }).click()
  await page.getByPlaceholder('如：招行工资卡').fill(accountName)
  await page.getByRole('spinbutton').fill(String(initialBalance))
  await page.getByRole('button', { name: '确认' }).click()

  const accountButton = page.getByRole('button', { name: new RegExp(accountName) })
  await expect(accountButton).toBeVisible()
  await expect(accountButton).toContainText(`可支配: ¥${initialBalance.toFixed(2)}`)

  await accountButton.click()
  await expect(page.getByRole('main')).toContainText(`¥${initialBalance.toFixed(2)}`)

  // ===== 5. 进入储蓄计划，新建计划 =====
  await page.getByRole('button', { name: '🎯 储蓄计划' }).click()
  await page.getByRole('button', { name: '➕ 新建计划' }).click()

  await page.getByRole('textbox').fill(planName)
  await page.getByRole('spinbutton').first().fill(String(targetAmount))
  await page.getByRole('button', { name: '确认' }).click()

  const planCard = page.getByTestId(`plan-card-${planName}`)

  await expect(planCard).toContainText(planName)
  await expect(planCard).toContainText('0.0%')
  await expect(planCard).toContainText(`¥${targetAmount.toFixed(2)}`)

  // ===== 6. 存入 =====
  await planCard.getByRole('button', { name: '存入' }).click()

  const depositDialog = page.getByRole('dialog')
  await expect(depositDialog).toBeVisible()
  await expect(depositDialog).toContainText('存入计划')

  const combobox = depositDialog.getByRole('combobox')
  await expect(combobox.locator('option', { hasText: accountName })).toHaveCount(1)
  await combobox.selectOption({ label: accountName })
  await expect(combobox).toHaveValue(/^\d+$/)

  await depositDialog.getByRole('spinbutton').fill(String(depositAmount))
  await depositDialog.getByRole('button', { name: '确认' }).click()
  await expect(depositDialog).toBeHidden()

  // 验证存入后的计划状态
  await expect(planCard).toContainText(`¥${depositAmount.toFixed(2)}`)
  await expect(planCard).toContainText(`${percentAfterDeposit}%`)

  // 验证存入后的账户可支配余额
  await expect(accountButton).toContainText(`可支配: ¥${unallocatedAfterDeposit.toFixed(2)}`)

  // ===== 7. 取出 =====
  await planCard.getByRole('button', { name: '取出' }).click()

  const withdrawDialog = page.getByRole('dialog')
  await expect(withdrawDialog).toBeVisible()
  await expect(withdrawDialog).toContainText('取出')

  const withdrawCombobox = withdrawDialog.getByRole('combobox')
  if ((await withdrawCombobox.count()) > 0) {
    await expect(withdrawCombobox.locator('option', { hasText: accountName })).toHaveCount(1)
    await withdrawCombobox.selectOption({ label: accountName })
    await expect(withdrawCombobox).toHaveValue(/^\d+$/)
  }

  await withdrawDialog.getByRole('spinbutton').fill(String(withdrawAmount))
  await withdrawDialog.getByPlaceholder('如：急用').fill('测试取出')
  await withdrawDialog.getByRole('button', { name: '确认' }).click()
  await expect(withdrawDialog).toBeHidden()

  // 验证取出后的计划状态
  await expect(planCard).toContainText(`¥${finalPlanAmount.toFixed(2)}`)
  await expect(planCard).toContainText(`${percentFinal}%`)

  // 验证取出后的账户可支配余额
  await expect(accountButton).toContainText(`可支配: ¥${unallocatedFinal.toFixed(2)}`)

  // 最终切回账户详情页验证
  await accountButton.click()
  await expect(page.getByRole('main')).toContainText(`¥${initialBalance.toFixed(2)}`) // 真实余额不变
  await expect(page.getByRole('main')).toContainText('未分配可支配')
  await expect(page.getByRole('main')).toContainText(`¥${unallocatedFinal.toFixed(2)}`)
})
