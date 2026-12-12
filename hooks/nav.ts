import type { PlanMilestone } from '../types'
import { orderForDrawing } from './layout'

/** An Up/Down arrow in an overflowing pane: the person's scroll key,
 *  one row, no pointer (the wheel always carries a pointer). */
export function isArrowScroll(e: { origin?: string; by: number; pointer?: unknown }): boolean {
  return e.origin === 'person' && Math.abs(e.by) === 1 && e.pointer == null
}

/** One step through `slugs`, clamped at both ends. A null or unknown
 *  current starts at the first (dir 1) or the last (dir -1). */
export function nextSelection(slugs: string[], current: string | null, dir: 1 | -1): string | null {
  if (slugs.length === 0) return null
  const i = current === null ? -1 : slugs.indexOf(current)
  if (i < 0) return dir === 1 ? slugs[0]! : slugs[slugs.length - 1]!
  return slugs[Math.max(0, Math.min(slugs.length - 1, i + dir))]!
}

/** Slugs in the order their header Buttons are drawn. */
export function headerSlugs(milestones: PlanMilestone[]): string[] {
  return orderForDrawing(milestones).map(m => m.slug)
}
