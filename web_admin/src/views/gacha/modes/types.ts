import type { PlayPoolPrize } from '@/api/playPool'

export interface PlayModeConfigContext {
  prizes: PlayPoolPrize[]
  memoryMatch: {
    roundsPerPurchase: number
    maxPairCount: number
  }
  normalizeMemoryMatchQuantities: () => void
}

export interface PlayModeIssue {
  level: 'warning' | 'error'
  text: string
}

export interface PlayModeFormModule {
  code: string
  defaultConfig: string
  prizeTable?: 'groupbuy'
  validate?: (ctx: PlayModeConfigContext) => PlayModeIssue | null
  applyConfig?: (config: Record<string, unknown>, ctx: PlayModeConfigContext) => void
}
