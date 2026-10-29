import { describe, it, expect } from 'vitest'
import {
  getTransactionTypeLabel,
  getTransactionTypeColor,
  getTransactionTypeIcon,
  isDeleted,
} from '@/utils/transaction'

describe('transaction utils', () => {
  it('getTransactionTypeLabel', () => {
    expect(getTransactionTypeLabel('add')).toBe('购买')
    expect(getTransactionTypeLabel('gift')).toBe('赠送')
    expect(getTransactionTypeLabel('consume')).toBe('消耗')
    expect(getTransactionTypeLabel('unknown')).toBe('unknown') // 兜底
  })

  it('getTransactionTypeColor', () => {
    expect(getTransactionTypeColor('add')).toContain('green')
    expect(getTransactionTypeColor('unknown')).toContain('gray')
  })

  it('getTransactionTypeIcon', () => {
    expect(getTransactionTypeIcon('add')).toBe('💰')
    expect(getTransactionTypeIcon('unknown')).toBe('📋')
  })

  it('isDeleted 边界', () => {
    expect(isDeleted(null)).toBe(false)
    expect(isDeleted(undefined as any)).toBe(false)
    expect(isDeleted('')).toBe(false)
    expect(isDeleted('2026-01-01')).toBe(true)
  })
})
