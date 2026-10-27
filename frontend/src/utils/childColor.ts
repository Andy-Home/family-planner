const CHILD_COLORS = [
  '#7c3aed',
  '#ec4899',
  '#f59e0b',
  '#10b981',
  '#3b82f6',
  '#ef4444',
  '#06b6d4',
  '#8b5cf6',
]

export function getChildColor(userId: number): string {
  return CHILD_COLORS[userId % CHILD_COLORS.length]
}
