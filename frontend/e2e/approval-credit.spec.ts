import { test, expect } from '@playwright/test'
import fs from 'fs'
import { apiGet, apiPost, firstChild, getTokenFromState } from './helpers/api'

const PARENT_STATE = 'playwright/.auth/user.json'
const CHILD_STATE = 'playwright/.auth/child.json'

test.use({ storageState: PARENT_STATE })

test.beforeEach(() => {
  if (!fs.existsSync(CHILD_STATE)) {
    test.skip(
      true,
      `需要 ${CHILD_STATE}（孩子登录态）。CI 由 core-flow 生成，本地请跑一次 core-flow。`,
    )
  }
})

test('家长核销券：待核销 → 确认 → 已核销', async ({ page, request }) => {
  test.setTimeout(60000)

  const parentToken = getTokenFromState(PARENT_STATE)
  const childToken = getTokenFromState(CHILD_STATE)
  const child = await firstChild(request, parentToken)

  const creditName = `E2E核销券_${Date.now()}`

  // ===== 1. 家长发券给孩子（家长行为，用家长 token）=====
  const awardRes = await apiPost<{ Count: number; Credits: any[] }>(
    request,
    parentToken,
    '/api/v1/reward-credits/award',
    {
      ChildUserID: child.ID,
      RewardName: creditName,
      RewardImage: '',
      Count: 1,
      Note: 'E2E 核销测试',
    },
  )
  const credit = awardRes.Credits?.[0]
  expect(credit?.ID, '发券失败，未拿到 credit.ID').toBeTruthy()

  // ===== 2. 孩子使用券（孩子行为，必须用孩子 token）=====
  await apiPost(request, childToken, `/api/v1/reward-credits/${credit.ID}/use`, {})

  // 前置验证：状态是 used
  const usedList = await apiGet<any[]>(
    request,
    parentToken,
    `/api/v1/reward-credits?child_user_id=${child.ID}&status=used`,
  )
  expect(usedList.some((c) => c.ID === credit.ID)).toBeTruthy()

  // ===== 3. 家长进审批中心，核销 =====
  await page.goto('/approvals')
  await page.getByRole('button', { name: /券核销/ }).click()

  const card = page.locator('div.border.border-orange-100').filter({ hasText: creditName }).first()
  await expect(card).toBeVisible({ timeout: 10000 })

  page.once('dialog', (d) => d.accept())
  await card.getByRole('button', { name: '✓ 确认核销' }).click()

  await expect(page.getByText('已核销')).toBeVisible({ timeout: 5000 })
  await expect(
    page.locator('div.border.border-orange-100').filter({ hasText: creditName }),
  ).toHaveCount(0, { timeout: 5000 })

  // ===== 4. API 终态：confirmed =====
  const confirmedList = await apiGet<any[]>(
    request,
    parentToken,
    `/api/v1/reward-credits?child_user_id=${child.ID}&status=confirmed`,
  )
  const confirmed = confirmedList.find((c) => c.ID === credit.ID)
  expect(confirmed, '券未出现在 confirmed 列表').toBeTruthy()
  expect(confirmed.Status).toBe('confirmed')
})

test('家长拒绝券：待核销 → 拒绝 → 回到待使用', async ({ page, request }) => {
  test.setTimeout(60000)

  const parentToken = getTokenFromState(PARENT_STATE)
  const childToken = getTokenFromState(CHILD_STATE)
  const child = await firstChild(request, parentToken)

  const creditName = `E2E拒绝券_${Date.now()}`

  // ===== 1. 家长发券 =====
  const awardRes = await apiPost<{ Count: number; Credits: any[] }>(
    request,
    parentToken,
    '/api/v1/reward-credits/award',
    {
      ChildUserID: child.ID,
      RewardName: creditName,
      RewardImage: '',
      Count: 1,
      Note: 'E2E 拒绝测试',
    },
  )
  const credit = awardRes.Credits?.[0]
  expect(credit?.ID).toBeTruthy()

  // ===== 2. 孩子使用券（孩子 token）=====
  await apiPost(request, childToken, `/api/v1/reward-credits/${credit.ID}/use`, {})

  // ===== 3. 家长审批中心拒绝 =====
  await page.goto('/approvals')
  await page.getByRole('button', { name: /券核销/ }).click()

  const card = page.locator('div.border.border-orange-100').filter({ hasText: creditName }).first()
  await expect(card).toBeVisible({ timeout: 10000 })

  page.once('dialog', (d) => d.accept())
  await card.getByRole('button', { name: '✗ 拒绝' }).click()

  await expect(page.getByText('已拒绝')).toBeVisible({ timeout: 5000 })
  await expect(
    page.locator('div.border.border-orange-100').filter({ hasText: creditName }),
  ).toHaveCount(0, { timeout: 5000 })

  // ===== 4. API 终态：回到 available，不在 confirmed =====
  const availableList = await apiGet<any[]>(
    request,
    parentToken,
    `/api/v1/reward-credits?child_user_id=${child.ID}&status=available`,
  )
  const available = availableList.find((c) => c.ID === credit.ID)
  expect(available, '券没有回到 available 状态（拒绝逻辑可能 bug）').toBeTruthy()
  expect(available.Status).toBe('available')

  const confirmedList = await apiGet<any[]>(
    request,
    parentToken,
    `/api/v1/reward-credits?child_user_id=${child.ID}&status=confirmed`,
  )
  expect(
    confirmedList.some((c) => c.ID === credit.ID),
    '被拒绝的券不应出现在 confirmed',
  ).toBe(false)
})
