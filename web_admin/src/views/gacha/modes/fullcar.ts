import type { PlayModeConfigContext, PlayModeFormModule, PlayModeIssue } from './types'

function validate(ctx: PlayModeConfigContext): PlayModeIssue | null {
  if (!ctx.prizes.some((prize) => !prize.specialKind)) {
    return { level: 'warning', text: '满车赏需至少配置一个普通条目' }
  }
  if (!ctx.prizes.some((prize) => prize.specialKind === 'SETTLEMENT')) {
    return { level: 'warning', text: '满车赏需至少配置一个结算奖' }
  }
  return null
}

const fullCarMode: PlayModeFormModule = {
  code: 'fullcar',
  defaultConfig: '{"seatCount":4}',
  validate,
}

export default fullCarMode
