import comboChainMode from './combochain'
import digMode from './dig'
import fullCarMode from './fullcar'
import gashaponMode from './gashapon'
import groupBuyMode from './groupbuy'
import memoryMatchMode from './memorymatch'
import type { PlayModeFormModule } from './types'

const modules: PlayModeFormModule[] = [
  memoryMatchMode,
  gashaponMode,
  fullCarMode,
  comboChainMode,
  digMode,
  groupBuyMode,
]

const moduleByCode = new Map(modules.map((item) => [item.code, item]))

export function playModeFormModule(code: string): PlayModeFormModule | undefined {
  return moduleByCode.get(code)
}

export type { PlayModeConfigContext, PlayModeFormModule, PlayModeIssue } from './types'
