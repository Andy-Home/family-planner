import { test, expect } from '@playwright/test'
import fs from 'fs'
import { apiGet, apiPost, ensureFragmentType, firstChild, getTokenFromState } from './helpers/api'

const PARENT_STATE = 'playwright/.auth/user.json'
const CHILD_STATE = 'playwright/.auth/child.json'

test.describe('孩子兑换券', () => {
  test.skip(
    !fs.existsSync(CHILD_STATE),
    `需要 ${CHILD_STATE}（孩子登录态）。请先跑 e2e/setup-child-auth.spec.ts 生成。`,
  )

  test.use({ storageState: CHILD_STATE })

  test('碎片足够 → 兑换 → 券待使用 + 碎片流水 -N + 余额减少', async ({ page, request }) => {
    test.setTimeout(60000)

    // ===== 1. 家长 token 造数据：碎片类型 + 兑换规则 + 足够碎片 =====
    const parentToken = getTokenFromState(PARENT_STATE)
    const child = await firstChild(request, parentToken)
    const fragType = await ensureFragmentType(request, parentToken)

    const ruleName = `E2E奶茶券_${Date.now()}`
    const rule = await apiPost<any>(request, parentToken, '/api/v1/reward-redemption-rules', {
      FragmentTypeID: fragType.ID,
      RewardName: ruleName,
      Tiers: [
        { cost: 3, amount: 1 },
        { cost: 5, amount: 2 },
      ],
      Active: true,
    })
    expect(rule?.ID).toBeTruthy()

    // 发 10 个碎片
    await apiPost(request, parentToken, '/api/v1/fragments/award', {
      ChildUserID: child.ID,
      FragmentTypeID: fragType.ID,
      Amount: 10,
      Note: 'E2E 测试发放',
    })

    // ===== 2. 记录"兑换前"状态 =====
    const beforeBalances = await apiGet<Array<{ TypeID: number; Amount: number }>>(
      request,
      parentToken,
      `/api/v1/fragments/balances?child_user_id=${child.ID}`,
    )
    const beforeBalance = beforeBalances.find((b) => b.TypeID === fragType.ID)?.Amount ?? 0
    expect(beforeBalance, '碎片余额不足，无法兑换').toBeGreaterThanOrEqual(3)

    const beforeLogs = await apiGet<any[]>(
      request,
      parentToken,
      `/api/v1/fragments/logs?child_user_id=${child.ID}&limit=100`,
    )
    const beforeRedeemCount = beforeLogs.filter(
      (l) => l.SourceType === 'redeem' && l.FragmentTypeID === fragType.ID,
    ).length

    // ===== 3. 孩子登录进奖励池，切碎片 Tab =====
    await page.goto('/rewards')
    await page.getByRole('button', { name: '💎 碎片' }).click()

    // ===== 4. 找规则卡片点"立即兑换" =====
    const ruleCard = page
      .locator('div[class*="from-purple-50"]')
      .filter({ hasText: ruleName })
      .first()
    await expect(ruleCard).toBeVisible({ timeout: 10000 })
    await expect(ruleCard.getByRole('button', { name: '立即兑换' })).toBeVisible()
    await ruleCard.getByRole('button', { name: '立即兑换' }).click()

    await expect(page.getByText(/已兑换/)).toBeVisible({ timeout: 10000 })

    // ===== 5. API 验证：碎片余额减少 =====
    const afterBalances = await apiGet<Array<{ TypeID: number; Amount: number }>>(
      request,
      parentToken,
      `/api/v1/fragments/balances?child_user_id=${child.ID}`,
    )
    const afterBalance = afterBalances.find((b) => b.TypeID === fragType.ID)?.Amount ?? 0
    expect(afterBalance, '碎片余额未减少').toBeLessThan(beforeBalance)
    const consumed = beforeBalance - afterBalance
    expect(consumed, '消耗碎片数应大于 0').toBeGreaterThan(0)

    // ===== 6. API 验证：碎片流水 +1，新增一条 redeem 记录 =====
    const afterLogs = await apiGet<any[]>(
      request,
      parentToken,
      `/api/v1/fragments/logs?child_user_id=${child.ID}&limit=100`,
    )
    const afterRedeemLogs = afterLogs.filter(
      (l) => l.SourceType === 'redeem' && l.FragmentTypeID === fragType.ID,
    )
    expect(afterRedeemLogs.length, '兑换流水未增加').toBe(beforeRedeemCount + 1)

    // 新增那条的 Amount 应该是 -consumed
    const newRedeemLog = afterRedeemLogs.find((l) => l.Amount === -consumed)
    expect(newRedeemLog, `未找到 Amount=${-consumed} 的兑换流水`).toBeTruthy()

    // ===== 7. UI 验证：碎片流水卡片出现 -consumed =====
    const logCard = page.locator('div.bg-white.rounded-2xl').filter({ hasText: '碎片流水' }).first()
    await expect(logCard).toBeVisible({ timeout: 5000 })
    await expect(logCard.getByText(`-${consumed}`, { exact: true }).first()).toBeVisible({
      timeout: 5000,
    })

    // ===== 8. 切券 Tab，验证新券出现 =====
    await page.getByRole('button', { name: '🎫 券' }).click()
    await expect(page.getByText(ruleName).first()).toBeVisible({ timeout: 5000 })

    // ===== 9. API 终态：孩子拿到 available 券，RuleID 匹配 =====
    const credits = await apiGet<any[]>(
      request,
      parentToken,
      `/api/v1/reward-credits?child_user_id=${child.ID}&status=available`,
    )
    const matched = credits.filter((c) => c.RuleID === rule.ID)
    expect(matched.length, '孩子没有拿到新券').toBeGreaterThan(0)
    expect(matched[0].RewardName).toBe(ruleName)
  })
})
