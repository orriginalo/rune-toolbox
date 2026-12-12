export interface Deadline { updatedAt: number; expiresAt: number }

export function lifetimeFraction(item: Deadline, now: number): number {
  const duration = item.expiresAt - item.updatedAt
  if (duration <= 0) return 0
  return Math.max(0, Math.min(1, (item.expiresAt - now) / duration))
}
