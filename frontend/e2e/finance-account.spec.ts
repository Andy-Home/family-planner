import { test, expect } from '@playwright/test'

test.use({ storageState: 'playwright/.auth/user.json' })

const randInt = (min: number, max: number) => Math.floor(Math.random() * (max - min + 1)) + min

test('家庭账本完整流程：新建账户 -> 记收入 -> 记支出', async ({ page }) => {
  test.setTimeout(60000)

  // ===== 测试数据（唯一化，避免重复运行冲突）=====
  const accountName = `账户Test_${Date.now()}`
  const initialBalance = randInt(1000, 20000)
  const incomeAmount = randInt(100, 5000)
  const expenseAmount = randInt(1, initialBalance - 1)
  const expectedAfterIncome = initialBalance + incomeAmount // 21089
  const expectedFinal = expectedAfterIncome - expenseAmount // 20989

  // ===== 1. 进入家庭账本 =====
  await page.goto('/finance') // 或你实际的路由，比如 /dashboard

  // ===== 2. 新建账户 =====
  await page.getByRole('button', { name: '➕ 新建账户' }).click()

  // 账户名（你的 AccountModal placeholder 是「如：招行工资卡」）
  await page.getByPlaceholder('如：招行工资卡').fill(accountName)

  // 初始余额（spinbutton 是 number 输入）
  const balanceInput = page.getByRole('spinbutton')
  await balanceInput.fill(String(initialBalance))

  // 提交
  await page.getByRole('button', { name: '确认' }).click()

  // ===== 断言 1：账户出现在左侧列表，余额正确 =====
  const accountButton = page.getByRole('button', {
    name: new RegExp(`${accountName}.*¥${initialBalance.toFixed(2)}`),
  })
  await expect(accountButton).toBeVisible()

  // ===== 3. 选中账户，验证详情面板 =====
  await accountButton.click()

  // 账户头部：名称 + 真实余额 + 未分配可支配
  await expect(page.getByRole('heading', { name: new RegExp(accountName) })).toBeVisible()
  await expect(page.getByRole('main')).toContainText(`¥${initialBalance.toFixed(2)}`)

  // ===== 4. 记收入 =====
  await page.getByRole('button', { name: '📥 记收入' }).click()

  // ⚠️ 这里 TransactionModal 里的金额输入框也是 spinbutton，
  //    但页面上可能有多个，建议用 Modal 作用域定位
  await page.getByRole('spinbutton').click()
  await page.getByRole('spinbutton').fill(String(incomeAmount))
  await page.getByRole('button', { name: '确认' }).click()

  // ===== 断言 2：余额更新 =====
  await expect(page.getByRole('main')).toContainText(`¥${expectedAfterIncome.toFixed(2)}`)
  await expect(page.getByRole('main')).toContainText(`+ ¥${incomeAmount.toFixed(2)}`)

  // ===== 5. 记支出 =====
  await page.getByRole('button', { name: '📤 记支出' }).click()
  await page.getByRole('spinbutton').click()
  await page.getByRole('spinbutton').fill(String(expenseAmount))
  await page.getByRole('button', { name: '确认' }).click()

  // ===== 断言 3：最终余额 =====
  await expect(page.getByRole('main')).toContainText(`¥${expectedFinal.toFixed(2)}`)
  await expect(page.getByRole('main')).toContainText(`- ¥${expenseAmount.toFixed(2)}`)
})
