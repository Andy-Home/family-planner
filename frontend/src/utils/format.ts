import type { Tier } from '@/api/credit'

/** 兑换档位文本。style: 'home' 用"个换"，'settings' 用"个 →" */
export function formatTiers(tiers: Tier[], style: 'home' | 'settings' = 'home'): string {
  const sep = style === 'home' ? '，' : '、'
  return tiers
    .map((t) =>
      style === 'home' ? `${t.cost} 个换 ${t.amount} 张` : `${t.cost} 个 → ${t.amount} 张`,
    )
    .join(sep)
}

/** 从后端 JSON 字符串解析 tiers，容错 */
export function parseTiers(json: string): Tier[] {
  try {
    const arr = JSON.parse(json)
    return Array.isArray(arr) ? arr : []
  } catch {
    return []
  }
}
