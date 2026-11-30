import type { PlayModeConfigContext, PlayModeFormModule, PlayModeIssue } from './types'

function validate(ctx: PlayModeConfigContext): PlayModeIssue | null {
  if (!ctx.prizes.some((prize) => prize.specialKind)) {
    return { level: 'warning', text: '吉祥赏需至少配置一个特别赏（Last/MVP/幸运）' }
  }
  if (!ctx.prizes.some((prize) => !prize.specialKind)) {
    return { level: 'warning', text: '吉祥赏需至少配置一个普通赏' }
  }
  return null
}

const gashaponMode: PlayModeFormModule = {
  code: 'gashapon',
  defaultConfig: '{}',
  validate,
}

export default gashaponMode
