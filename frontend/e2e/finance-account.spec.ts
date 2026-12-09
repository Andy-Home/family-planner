import { test, expect } from '@playwright/test'

test.use({ storageState: 'playwright/.auth/user.json' })

const randInt = (min: number, max: number) => Math.floor(Math.random() * (max - min + 1)) + min

test('家庭账本完整流程：新建账户 -> 记收入 -> 记支出', async ({ page }) => {
  test.setTimeout(60000)

  // ===== 测试数据 =====
  const accountName = `账户Test_${Date.now()}`
  const initialBalance = randInt(1000, 20000)
  const incomeAmount = randInt(100, 5000)
  const expenseAmount = randInt(1, initialBalance - 1)
  const expectedAfterIncome = initialBalance + incomeAmount
  const expectedFinal = expectedAfterIncome - expenseAmount

  // ===== 1. 进入家庭账本 =====
  await page.goto('/finance')

  // ⭐ 新增：等待分类加载完成（间接验证——打开一次记收入看下拉是否有选项）
  // 或者直接切到分类页确认（如果路由允许）
  // 这里用最简单的方式：等主区域加载完，再打开记收入
  await expect(page.getByRole('button', { name: '📥 记收入' })).toBeVisible()

  // ===== 2. 新建账户 =====
  await page.getByRole('button', { name: '➕ 新建账户' }).click()
  await page.getByPlaceholder('如：招行工资卡').fill(accountName)
  await page.getByRole('spinbutton').fill(String(initialBalance))
  await page.getByRole('button', { name: '确认' }).click()

  const accountButton = page.getByRole('button', {
    name: new RegExp(`${accountName}.*¥${initialBalance.toFixed(2)}`),
  })
  await expect(accountButton).toBeVisible()
  await accountButton.click()

  await expect(page.getByRole('heading', { name: new RegExp(accountName) })).toBeVisible()
  await expect(page.getByRole('main')).toContainText(`¥${initialBalance.toFixed(2)}`)

  // ===== 3. 记收入 =====
  // ===== 3. 记收入 =====
  await page.getByRole('button', { name: '📥 记收入' }).click()

  const incomeDialog = page.getByRole('dialog')
  await expect(incomeDialog).toBeVisible()

  // 获取收入分类下拉框
  const incomeCategorySelect = incomeDialog.getByRole('combobox').last()

  await expect(incomeCategorySelect).toBeVisible()

  // 根据分类名称查找实际 option
  const salaryOption = incomeCategorySelect.locator('option').filter({
    hasText: '工资',
  })

  await expect(salaryOption).toHaveCount(1)

  // 获取分类 ID
  const salaryCategoryId = await salaryOption.getAttribute('value')

  if (!salaryCategoryId || salaryCategoryId === '0') {
    throw new Error('工资分类 ID 无效')
  }

  // 选择工资分类
  await incomeCategorySelect.selectOption(salaryCategoryId)

  // 填金额
  await incomeDialog.getByRole('spinbutton').fill(String(incomeAmount))

  // 提交
  await incomeDialog.getByRole('button', { name: '确认' }).click()
  await expect(incomeDialog).toBeHidden()

  // ===== 断言：余额更新 =====
  await expect(page.getByRole('main')).toContainText(`¥${expectedAfterIncome.toFixed(2)}`)
  await expect(page.getByRole('main')).toContainText(`+ ¥${incomeAmount.toFixed(2)}`)

  // ===== 4. 记支出 =====
  await page.getByRole('button', { name: '📤 记支出' }).click()

  const expenseDialog = page.getByRole('dialog')
  await expect(expenseDialog).toBeVisible()

  // ⭐ 选择支出分类（餐饮）
  const expenseCategorySelect = expenseDialog.getByRole('combobox').last()

  await expect(expenseCategorySelect).toBeVisible()

  const diningOption = expenseCategorySelect.locator('option').filter({
    hasText: '餐饮',
  })

  await expect(diningOption).toHaveCount(1)

  const diningCategoryId = await diningOption.getAttribute('value')

  if (!diningCategoryId || diningCategoryId === '0') {
    throw new Error('餐饮分类 ID 无效')
  }

  await expenseCategorySelect.selectOption(diningCategoryId)

  await expenseDialog.getByRole('spinbutton').fill(String(expenseAmount))
  await expenseDialog.getByRole('button', { name: '确认' }).click()
  await expect(expenseDialog).toBeHidden()

  // ===== 断言：最终余额 =====
  await expect(page.getByRole('main')).toContainText(`¥${expectedFinal.toFixed(2)}`)
  await expect(page.getByRole('main')).toContainText(`- ¥${expenseAmount.toFixed(2)}`)
})
