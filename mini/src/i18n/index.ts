import { createI18n } from 'vue-i18n'

import enUS from './locales/en-US.json'
import zhCN from './locales/zh-CN.json'

// vue-i18n 初始化（规范 06-i18n-styling 第 1 条）：locale 与 fallbackLocale 一致
// 新增文案必须同步补齐两个 locale 文件（严禁模板硬编码）
export const i18n = createI18n({
  legacy: false,
  locale: 'zh-CN',
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
  },
})

// 微信小程序构建使用 vue-i18n runtime-only，运行时不会编译带 {name} 的文案，
// 会原样返回 "{n}抽"。这里在 t() 返回值上做一次兜底插值，H5 已插值的文本不受影响。
type TranslateFn = (key: string, ...args: unknown[]) => unknown
const globalComposer = i18n.global as unknown as { t: TranslateFn }
const rawTranslate = globalComposer.t.bind(globalComposer)

function interpolate(message: string, params: Record<string, unknown>): string {
  return message.replace(/\{(\w+)\}/g, (placeholder, key: string) =>
    Object.prototype.hasOwnProperty.call(params, key) ? String(params[key]) : placeholder,
  )
}

globalComposer.t = (key: string, ...args: unknown[]): unknown => {
  const result = rawTranslate(key, ...args)
  if (typeof result !== 'string') return result
  const params = args.find(
    (arg): arg is Record<string, unknown> => !!arg && typeof arg === 'object' && !Array.isArray(arg),
  )
  return params ? interpolate(result, params) : result
}

export default i18n
