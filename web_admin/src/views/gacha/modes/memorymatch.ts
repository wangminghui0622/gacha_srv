import type { PlayModeConfigContext, PlayModeFormModule, PlayModeIssue } from './types'

const DEFAULT_CONFIG = '{"followGlobal":true,"roundsPerPurchase":3,"maxPairCount":3,"patternWeights":[1,1,1,1,1,1,1,1,1],"facePresets":[{"presetId":1,"name":"默认","faces":[]}],"backPresets":[{"presetId":1,"name":"默认","backImageUrl":"","faceBackgroundImageUrl":""}]}'

function validate(ctx: PlayModeConfigContext): PlayModeIssue | null {
  if (!ctx.prizes.some((prize) => prize.isPrize !== false)) {
    return { level: 'warning', text: '请至少添加一个有奖档（商品）' }
  }
  const { roundsPerPurchase, maxPairCount } = ctx.memoryMatch
  if (!Number.isFinite(roundsPerPurchase) || roundsPerPurchase < 1 || roundsPerPurchase > 100) {
    return { level: 'warning', text: '回合数需为 1-100' }
  }
  if (!Number.isFinite(maxPairCount) || maxPairCount < 1 || maxPairCount > 27) {
    return { level: 'warning', text: '每回合最大碰数需为 1-27' }
  }
  const maxTarget = Math.round(roundsPerPurchase) * Math.round(maxPairCount)
  ctx.normalizeMemoryMatchQuantities()
  const usedTargets = new Map<number, number>()
  const usedSkus = new Set<number>()
  for (let i = 0; i < ctx.prizes.length; i += 1) {
    const prize = ctx.prizes[i]
    if (!prize) continue
    if (Number(prize.prizeType ?? 0) === 3 || Number(prize.childPoolId ?? 0) > 0 || prize.hasParent) {
      return { level: 'error', text: `第 ${i + 1} 个奖档是箱子/子赏，对对碰不支持，请改成商品或删除` }
    }
    const skuId = Number(prize.skuId ?? 0)
    if (Number(prize.prizeType ?? 0) === 2 && skuId > 0) {
      if (usedSkus.has(skuId)) {
        return { level: 'error', text: `同一商品不能重复配置：${prize.name}` }
      }
      usedSkus.add(skuId)
    }
    const target = Number(prize.targetValue ?? 0)
    if (!Number.isInteger(target) || target < 0) {
      return { level: 'warning', text: `第 ${i + 1} 个奖档的目标碰数必须是 0-${maxTarget} 的整数` }
    }
    if (target > maxTarget) {
      return { level: 'warning', text: `第 ${i + 1} 个奖档的目标碰数 ${target} 超过总碰数上限 ${maxTarget}` }
    }
    if (usedTargets.has(target)) {
      return {
        level: 'error',
        text: `目标碰数重复：${target}（第 ${usedTargets.get(target)! + 1} 个和第 ${i + 1} 个奖档），请改成不同的值`,
      }
    }
    usedTargets.set(target, i)
    if (Number(prize.weight ?? 0) <= 0) {
      return { level: 'warning', text: `第 ${i + 1} 个奖档的权重必须大于 0` }
    }
  }
  return null
}

const memoryMatchMode: PlayModeFormModule = {
  code: 'memorymatch',
  defaultConfig: DEFAULT_CONFIG,
  validate,
  applyConfig(config, ctx) {
    config.roundsPerPurchase = Math.round(ctx.memoryMatch.roundsPerPurchase)
    config.maxPairCount = Math.round(ctx.memoryMatch.maxPairCount)
  },
}

export default memoryMatchMode
