<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onReachBottom, onUnload } from '@dcloudio/uni-app'
import { useI18n } from 'vue-i18n'

import * as gashaponApi from '@/services/gashapon'
import * as userApi from '@/services/user'
import { useAuthStore } from '@/store/authStore'
import { formatMoney, formatUnix } from '@/utils/format'
import { randomUUID } from '@/utils/id'

import type { DigPrizeItem, GashaponDetailResponse, GashaponRecordItem, GashaponSpecialPrizeItem } from '@/services/types'

const { t } = useI18n()
const auth = useAuthStore()

// 与后端一致：吉祥赏没有列表端点，默认进入 1 号许愿机；支持 ?configId= 预览指定池。
const configId = ref(1)

const phase = ref<'idle' | 'submitting' | 'polling' | 'revealing' | 'done'>('idle')
const activeTab = ref<'prizes' | 'records'>('prizes')
const detail = ref<GashaponDetailResponse | null>(null)
const selectedCount = ref<number | null>(null)
const record = ref<GashaponRecordItem | null>(null)
const records = ref<GashaponRecordItem[]>([])
const failed = ref(false)
const sentBefore = ref(new Map<number, number>())
const PRIZE_PAGE_SIZE = 60
const visiblePrizeCount = ref(PRIZE_PAGE_SIZE)

let pollTimer: ReturnType<typeof setInterval> | null = null

interface PrizeCardView {
  key: string
  badge: string
  name: string
  imageUrl: string
  meta: string
  count: string
  special: boolean
}

const isSettled = computed(() => detail.value?.status === 2)
const remaining = computed(() => detail.value?.remainingTickets ?? 0)
const total = computed(() => detail.value?.totalTickets ?? 0)
const progressPercent = computed(() => {
  if (total.value <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((remaining.value / total.value) * 100)))
})
const luckyHero = computed(() =>
  (detail.value?.specialPrizes ?? []).find((p) => p.specialKind === 'LUCKY' && p.imageUrl) ??
  (detail.value?.specialPrizes ?? []).find((p) => p.specialKind === 'LUCKY'),
)
const heroImage = computed(
  () =>
    luckyHero.value?.imageUrl ||
    (detail.value?.specialPrizes ?? []).find((p) => p.imageUrl)?.imageUrl ||
    (detail.value?.prizes ?? []).find((p) => p.imageUrl)?.imageUrl ||
    '/static/art/gashapon.png',
)
const heroTag = computed(() => {
  const p = luckyHero.value
  if (!p) return ''
  const badge = specialBadge(p).replace(/赏$/, '')
  return p.specialKind === 'LUCKY' && p.stageOrder > 0 ? `阶段${badge}` : badge
})
const specialWon = computed(() =>
  (detail.value?.specialPrizes ?? []).filter((p) => (sentBefore.value.get(p.prizeIndex) ?? 0) < p.sent),
)
const countOptions = computed(() => {
  const base = [1, 3, 10, 50]
  const opts = base.map((n) => ({
    label: t('gashapon.countUnit', { n }),
    value: n,
    disabled: n > remaining.value,
  }))
  if (remaining.value > 0 && remaining.value <= 100 && !base.includes(remaining.value)) {
    opts.push({ label: `${t('gashapon.allCount')} ${remaining.value}`, value: remaining.value, disabled: false })
  }
  return opts
})
// 普通赏按赏别从高到低展示；未配置的赏别排在有配置的赏别之后。
const gradeOrder = ['SP', 'SSR', 'UR', 'SS', 'SR', 'S', 'A', 'B', 'C', 'D', 'E', 'N']
function gradeRank(grade?: string): number {
  const index = gradeOrder.indexOf((grade || '').trim().toUpperCase())
  return index >= 0 ? index : gradeOrder.length
}

// 小概率保留 3 位有效小数，避免 1/3000 显示成 0.03%。
function formatProbability(pct: number): string {
  if (!Number.isFinite(pct)) return '0.00'
  return pct > 0 && pct < 1 ? String(Number(pct.toFixed(3))) : pct.toFixed(2)
}

const prizeCards = computed<PrizeCardView[]>(() => {
  const cards: PrizeCardView[] = []
  // 特别赏在上：Lucky 各阶段 -> Last -> MVP。
  const specialPrizes = (detail.value?.specialPrizes ?? [])
    .slice()
    .sort((a, b) => a.prizeIndex - b.prizeIndex)
  for (const p of specialPrizes) {
    const name = p.name || p.prize.itemName || prizeText(p.prize)
    let meta = kindText(p.specialKind)
    if (p.specialKind === 'LUCKY') {
      if ((p.stageStart ?? 0) > 0 && (p.stageEnd ?? 0) > 0) {
        meta = t('gashapon.stageRange', { start: p.stageStart, end: p.stageEnd })
      } else if (p.stageOrder > 0) {
        meta = t('gashapon.stageText', { n: p.stageOrder })
      }
    }
    cards.push({
      key: `s-${p.prizeIndex}`,
      badge: specialBadge(p),
      name,
      imageUrl: p.imageUrl || '',
      meta,
      count: p.quantity > 0 ? String(p.quantity) : '',
      special: true,
    })
  }
  // 普通赏按 SP -> A -> B -> C 排列，C 赏在最后。
  const regularPrizes = (detail.value?.prizes ?? [])
    .filter((item) => item.isPrize)
    .slice()
    .sort(
      (a, b) =>
        gradeRank(a.prizeGrade) - gradeRank(b.prizeGrade) || a.prizeIndex - b.prizeIndex,
    )
  for (const p of regularPrizes) {
    const pct = total.value > 0 ? (p.quantity / total.value) * 100 : 0
    cards.push({
      key: `p-${p.prizeIndex}`,
      badge: gradeBadge(p.prizeGrade || '普通'),
      name: p.name || p.prize.itemName || prizeText(p.prize),
      imageUrl: p.imageUrl || '',
      meta: t('gashapon.probability', { value: formatProbability(pct) }),
      count: '',
      special: false,
    })
  }
  return cards
})

const visiblePrizeCards = computed(() => prizeCards.value.slice(0, visiblePrizeCount.value))
const hasMorePrizes = computed(() => visiblePrizeCount.value < prizeCards.value.length)

function gradeBadge(grade?: string): string {
  const g = (grade || '普通').trim()
  return g.endsWith('赏') ? g : `${g}赏`
}

function specialBadge(p: GashaponSpecialPrizeItem): string {
  if (p.prizeGrade) return gradeBadge(p.prizeGrade)
  if (p.specialKind === 'LUCKY') return 'Lucky赏'
  return kindText(p.specialKind)
}

function kindBadge(kind: string): string {
  if (kind === 'LAST') return '🏆'
  if (kind === 'MVP') return '👑'
  return '🍀'
}

function kindText(kind: string): string {
  if (kind === 'LAST') return t('gashapon.kindLast')
  if (kind === 'MVP') return t('gashapon.kindMvp')
  return t('gashapon.kindLucky')
}

function prizeText(p: DigPrizeItem): string {
  if (p.kind === 1) return t('gashapon.prizeCash', { amount: formatMoney(p.amount) })
  if (p.kind === 2) return t('gashapon.prizePoints', { n: p.points })
  if (p.kind === 5) return t('gashapon.prizeGoods', { name: p.itemName || '奖品' })
  return t('gashapon.prizeCoupon', { name: p.couponName || p.couponTemplateNo })
}

function specialLine(p: GashaponSpecialPrizeItem): string {
  const stage = p.specialKind === 'LUCKY' && p.stageOrder > 0 ? ` · ${t('gashapon.stageText', { n: p.stageOrder })}` : ''
  return `${kindText(p.specialKind)}${stage} · ${prizeText(p.prize)}`
}

function specialPercent(p: GashaponSpecialPrizeItem): number {
  return p.quantity > 0 ? Math.round((p.sent / p.quantity) * 100) : 0
}

async function loadDetail() {
  visiblePrizeCount.value = PRIZE_PAGE_SIZE
  try {
    detail.value = await gashaponApi.getGashapon(configId.value)
  } catch (err) {
    detail.value = null
    uni.showToast({ title: (err as Error).message, icon: 'none' })
  }
}

async function loadRecords() {
  try {
    records.value = (await gashaponApi.listGashaponRecords({ page: 1, pageSize: 20 })).items
  } catch {
    // 记录列表失败不阻塞主流程
  }
}

async function refreshProfile() {
  try {
    auth.setUser(await userApi.getProfile())
  } catch {
    // 401 由适配器统一处理
  }
}

async function refreshAll() {
  await Promise.allSettled([loadDetail(), loadRecords(), refreshProfile()])
  selectedCount.value = null
}

function stopPoll() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function startPoll(requestId: string) {
  phase.value = 'polling'
  let tries = 0
  pollTimer = setInterval(async () => {
    tries += 1
    try {
      const res = await gashaponApi.listGashaponRecords({ requestId })
      if (res.items.length > 0) {
        stopPoll()
        phase.value = 'revealing'
        setTimeout(async () => {
          record.value = res.items[0] ?? null
          failed.value = false
          phase.value = 'done'
          await refreshAll()
        }, 1600)
      }
    } catch {
      // 记录未落库或网络抖动：继续轮询
    }
    if (tries >= 30) {
      stopPoll()
      record.value = null
      failed.value = true
      phase.value = 'done'
      void refreshAll()
    }
  }, 1000)
}

function selectCount(n: number) {
  if (phase.value !== 'idle' || isSettled.value || n > remaining.value) return
  selectedCount.value = selectedCount.value === n ? null : n
}

function onKnobClick() {
  if (phase.value !== 'idle' || isSettled.value || remaining.value <= 0) return
  if (selectedCount.value === null) selectedCount.value = 1
  uni.showToast({ title: t('gashapon.clickToPlay'), icon: 'none' })
}

async function buy() {
  if (selectedCount.value === null) return
  sentBefore.value = new Map((detail.value?.specialPrizes ?? []).map((p) => [p.prizeIndex, p.sent]))
  phase.value = 'submitting'
  try {
    const key = randomUUID()
    const res = await gashaponApi.gashaponBuy(configId.value, selectedCount.value, key)
    if (res.status === 'success') {
      const existing = await gashaponApi.listGashaponRecords({ requestId: res.requestId })
      if (existing.items.length > 0) {
        record.value = existing.items[0] ?? null
        failed.value = false
        phase.value = 'done'
        await refreshAll()
        return
      }
    }
    startPoll(res.requestId)
  } catch (err) {
    phase.value = 'idle'
    uni.showModal({ title: t('gashapon.failTitle'), content: (err as Error).message, showCancel: false })
  }
}

function onBuyClick() {
  if (selectedCount.value === null) {
    uni.showToast({ title: t('gashapon.selectCount'), icon: 'none' })
    return
  }
  if (phase.value !== 'idle' || isSettled.value || remaining.value <= 0) return
  const unitPrice = Number(detail.value?.price ?? 0)
  const totalPrice = (unitPrice * selectedCount.value).toFixed(2)
  uni.showModal({
    title: t('gashapon.confirmTitle'),
    content: t('gashapon.confirmText', { count: selectedCount.value, price: totalPrice }),
    confirmText: t('common.confirm'),
    cancelText: t('common.cancel'),
    success: (res) => {
      if (res.confirm) void buy()
    },
  })
}

function onRefresh() {
  void refreshAll()
  uni.showToast({ title: t('gashapon.refresh'), icon: 'none' })
}

function showRules() {
  uni.showModal({
    title: t('gashapon.ruleTitle'),
    content: t('gashapon.rulesText'),
    showCancel: false,
    confirmText: t('common.confirm'),
  })
}

function backToDraw() {
  phase.value = 'idle'
  record.value = null
  failed.value = false
  void refreshAll()
}

function openRecords() {
  activeTab.value = 'records'
  backToDraw()
}

onLoad(async (query) => {
  let raw = Number(query?.configId ?? query?.poolId ?? 0)
  // #ifdef H5
  if (!raw && typeof window !== 'undefined') {
    const match = window.location.hash.match(/[?&]configId=(\d+)/)
    if (match) raw = Number(match[1])
  }
  // #endif
  if (Number.isFinite(raw) && raw > 0) {
    configId.value = raw
  } else {
    const pools = await gashaponApi.listPlayPools('gashapon').catch(() => [])
    if (pools.length > 0) configId.value = pools[pools.length - 1].poolId
  }
  await loadDetail()
  await Promise.allSettled([loadRecords(), refreshProfile()])
})
onUnload(stopPoll)
onReachBottom(() => {
  if (activeTab.value !== 'prizes' || !hasMorePrizes.value) return
  visiblePrizeCount.value += PRIZE_PAGE_SIZE
})
</script>

<template>
  <view class="gashapon-page">
    <view class="top-area">
    <view class="shipping-bar">
      <text class="shipping-icon">🔔</text>
      <text class="shipping-text">{{ t('gashapon.shippingTip') }}</text>
    </view>

    <template v-if="detail">
      <view class="machine-card">
        <view class="machine-head">
          <view class="machine-title">{{ detail.name }}</view>
          <view class="machine-stats">
            <view class="stat-pill">单价 {{ formatMoney(detail.price) }}/抽</view>
            <view class="stat-pill">共{{ detail.totalTickets }}抽</view>
          </view>
        </view>

        <view class="machine-body">
          <view class="gauge gauge-left">
            <view class="gauge-fill" :style="{ height: progressPercent + '%' }"></view>
          </view>
          <view class="machine-stage">
            <image v-if="heroImage" class="hero-image" :src="heroImage" mode="aspectFill" />
            <view v-else class="hero-placeholder">🎁</view>
            <view class="stage-glow"></view>
            <view v-if="heroTag" class="hero-tag">{{ heroTag }}</view>
          </view>
          <view class="gauge gauge-right">
            <view class="gauge-fill" :style="{ height: progressPercent + '%' }"></view>
          </view>
          <view class="gauge-label gauge-label-left">{{ progressPercent }}%</view>
          <view class="gauge-label gauge-label-right">{{ progressPercent }}%</view>
        </view>

        <view class="machine-foot">
          <view class="remaining-box">剩<text class="remaining-num">{{ detail.remainingTickets }}</text>抽</view>
          <view class="knob" :class="{ disabled: isSettled || remaining <= 0 }" @click="onKnobClick">
            <view class="knob-inner">抽</view>
          </view>
        </view>
        <view class="play-hint" @click="onKnobClick">{{ t('gashapon.clickToPlay') }}</view>
      </view>

      <view class="side-actions">
        <view class="side-btn" @click="showRules">{{ t('gashapon.rules') }}</view>
        <view class="side-btn" @click="onRefresh">{{ t('gashapon.refresh') }}</view>
      </view>

      <view class="tab-bar">
        <view class="tab" :class="{ active: activeTab === 'prizes' }" @click="activeTab = 'prizes'">
          {{ t('gashapon.overviewTab') }}
        </view>
        <view class="tab" :class="{ active: activeTab === 'records' }" @click="activeTab = 'records'">
          {{ t('gashapon.records') }}
        </view>
      </view>
    </template>
    </view>

    <template v-if="detail">
      <view v-if="activeTab === 'prizes'" class="prize-grid">
        <view v-for="card in visiblePrizeCards" :key="card.key" class="prize-card">
          <view class="prize-image-wrap">
            <image v-if="card.imageUrl" class="prize-image" :src="card.imageUrl" mode="aspectFill" />
            <view v-else class="prize-placeholder">{{ card.special ? '🍀' : '🎁' }}</view>
            <view class="grade-tag">{{ card.badge }}</view>
            <view v-if="card.count" class="qty-tag">×{{ card.count }}</view>
          </view>
          <view class="prize-name">{{ card.name }}</view>
          <view class="prize-meta">{{ card.meta }}</view>
        </view>
        <view v-if="prizeCards.length === 0" class="empty-panel">{{ t('gashapon.empty') }}</view>
      </view>

      <view v-else class="records-panel">
        <view v-if="records.length > 0">
          <view v-for="r in records" :key="r.recordId" class="record-row">
            <view class="record-main">
              <text class="record-entries">{{ r.entries.map((e) => e.name).join('、') }}</text>
              <text class="record-count">{{ t('gashapon.recordCount', { n: r.count }) }}</text>
            </view>
            <view class="record-sub">
              <text class="record-price money">{{ formatMoney(r.price) }}</text>
              <text class="record-time">{{ formatUnix(r.createdAt) }}</text>
            </view>
          </view>
        </view>
        <view v-else class="empty-panel">{{ t('gashapon.recordEmpty') }}</view>
      </view>

      <view class="draw-bar">
        <view class="draw-counts">
          <view
            v-for="opt in countOptions"
            :key="opt.value"
            class="count-chip"
            :class="{ selected: selectedCount === opt.value, disabled: opt.disabled || phase !== 'idle' || isSettled }"
            @click="selectCount(opt.value)"
          >
            {{ opt.label }}
          </view>
        </view>
        <view
          class="draw-cta"
          :class="{ disabled: selectedCount === null || isSettled || remaining <= 0 || phase !== 'idle' }"
          @click="onBuyClick"
        >
          {{ t('gashapon.drawNow') }}
          <text v-if="selectedCount" class="cta-price">¥{{ (Number(detail.price) * selectedCount).toFixed(2) }}</text>
        </view>
      </view>

      <view v-if="phase !== 'idle'" class="phase-mask">
        <view v-if="phase !== 'done'" class="phase-card">
          <view class="phase-egg" :class="{ shake: phase !== 'submitting' }">🥚</view>
          <view class="phase-text">
            {{
              phase === 'submitting'
                ? t('gashapon.submitting')
                : phase === 'polling'
                  ? t('gashapon.submitted')
                  : t('gashapon.revealing')
            }}
          </view>
          <view v-if="phase !== 'revealing'" class="spinner"></view>
        </view>

        <view v-else class="result-card">
          <template v-if="record">
            <view class="result-emoji">{{ record.entries.some((e) => e.isPrize) ? '🎉' : '🥚' }}</view>
            <view class="result-title">{{ t('gashapon.resultTitle') }}</view>
            <view class="result-entries">
              <view v-for="(e, i) in record.entries" :key="i" class="result-entry">
                <text>{{ e.isPrize ? '🎁' : '🥚' }}</text>
                <text>{{ e.name }}</text>
              </view>
            </view>
            <view v-if="specialWon.length > 0" class="special-won">
              <view class="special-won-title">✨ {{ t('gashapon.specialTriggered') }}</view>
              <view v-for="p in specialWon" :key="p.prizeIndex" class="special-won-row">
                <text>{{ kindBadge(p.specialKind) }}</text>
                <text>{{ specialLine(p) }}</text>
                <view class="special-progress">
                  <view class="special-progress-fill" :style="{ width: specialPercent(p) + '%' }"></view>
                </view>
              </view>
            </view>
            <view v-if="isSettled" class="settled-tip">{{ t('gashapon.settledTip') }}</view>
            <view class="result-actions">
              <view class="result-btn primary" @click="backToDraw">{{ t('gashapon.backDraw') }}</view>
              <view class="result-btn" @click="openRecords">{{ t('gashapon.records') }}</view>
            </view>
          </template>
          <template v-else-if="failed">
            <view class="result-emoji">😢</view>
            <view class="result-title">{{ t('gashapon.failTitle') }}</view>
            <view class="result-thanks">{{ t('gashapon.failText') }}</view>
            <view class="result-actions">
              <view class="result-btn primary" @click="backToDraw">{{ t('gashapon.retry') }}</view>
            </view>
          </template>
        </view>
      </view>
    </template>

    <view v-else class="empty-panel page-empty">{{ t('gashapon.empty') }}</view>
  </view>
</template>

<style scoped lang="scss">
$neon: #b6ff3b;
$neon-soft: rgba(182, 255, 59, 0.45);
$orange: #ff9f1a;
$bg: #050906;

.gashapon-page {
  position: relative;
  min-height: 100vh;
  padding: 20rpx 24rpx 240rpx;
  background:
    radial-gradient(circle at 50% 0%, rgba(34, 110, 62, 0.55), transparent 46%),
    radial-gradient(circle at 0% 40%, rgba(13, 74, 39, 0.35), transparent 40%),
    $bg;
  color: #ecf8e3;
}

// 上方区域固定：滚动时只让下面的奖品/记录滚动
.top-area {
  position: sticky;
  top: 0;
  /* #ifdef H5 */
  top: var(--window-top, 0px);
  /* #endif */
  z-index: 10;
  margin: -20rpx -24rpx 0;
  padding: 20rpx 24rpx 12rpx;
  background:
    radial-gradient(circle at 50% 0%, rgba(34, 110, 62, 0.55), transparent 46%),
    $bg;
  box-shadow: 0 16rpx 30rpx rgba(0, 0, 0, 0.45);
}

.shipping-bar {
  display: flex;
  align-items: center;
  gap: 10rpx;
  margin-bottom: 18rpx;
  padding: 14rpx 20rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.24);
  border-radius: 999rpx;
  background: rgba(20, 52, 28, 0.55);
  color: #dfffd2;
  font-size: 24rpx;

  .shipping-icon {
    font-size: 26rpx;
  }

  .shipping-text {
    flex: 1;
    min-width: 0;
  }
}

.machine-card {
  position: relative;
  margin-right: 58rpx;
  padding: 26rpx 22rpx 30rpx;
  border: 2rpx solid rgba(182, 255, 59, 0.42);
  border-radius: 36rpx;
  background:
    linear-gradient(160deg, rgba(28, 86, 52, 0.92), rgba(6, 24, 14, 0.97) 62%),
    #07120b;
  box-shadow:
    0 0 40rpx rgba(61, 255, 128, 0.18),
    inset 0 0 60rpx rgba(46, 255, 123, 0.08);

  &::before {
    content: '';
    position: absolute;
    inset: 10rpx;
    border: 1rpx solid rgba(182, 255, 59, 0.16);
    border-radius: 28rpx;
    pointer-events: none;
  }
}

.machine-head {
  position: relative;
  z-index: 1;
  text-align: center;

  .machine-title {
    overflow: hidden;
    color: $neon;
    font-size: 34rpx;
    font-weight: 700;
    text-overflow: ellipsis;
    text-shadow: 0 0 18rpx rgba(182, 255, 59, 0.55);
    white-space: nowrap;
  }

  .machine-stats {
    display: flex;
    justify-content: center;
    gap: 14rpx;
    margin-top: 14rpx;

    .stat-pill {
      padding: 6rpx 18rpx;
      border: 1rpx solid rgba(182, 255, 59, 0.45);
      border-radius: 999rpx;
      background: rgba(15, 38, 23, 0.8);
      color: #eaffd9;
      font-size: 22rpx;
    }
  }
}

.machine-body {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18rpx;
  margin-top: 24rpx;
  padding: 0 34rpx;

  .machine-stage {
    position: relative;
    flex: 1;
    height: 380rpx;
    overflow: hidden;
    border: 3rpx solid rgba(182, 255, 59, 0.6);
    border-radius: 26rpx;
    background: radial-gradient(circle at 50% 40%, #154523, #06140c 72%);
    box-shadow:
      0 0 28rpx rgba(71, 255, 136, 0.35),
      inset 0 0 36rpx rgba(7, 20, 12, 0.8);
  }

  .hero-image,
  .hero-placeholder {
    width: 100%;
    height: 100%;
  }

  .hero-image {
    display: block;
  }

  .hero-placeholder {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 150rpx;
  }

  .stage-glow {
    position: absolute;
    inset: auto 0 0;
    height: 45%;
    background: linear-gradient(180deg, transparent, rgba(0, 0, 0, 0.32));
    pointer-events: none;
  }

  .hero-tag {
    position: absolute;
    left: 18rpx;
    bottom: 18rpx;
    padding: 8rpx 18rpx;
    border-radius: 999rpx;
    background: linear-gradient(90deg, rgba(255, 159, 26, 0.92), rgba(255, 214, 92, 0.92));
    color: #251300;
    font-size: 22rpx;
    font-weight: 700;
  }

  .gauge {
    position: relative;
    width: 22rpx;
    height: 300rpx;
    overflow: hidden;
    border: 1rpx solid rgba(182, 255, 59, 0.4);
    border-radius: 999rpx;
    background: rgba(4, 12, 7, 0.7);

    .gauge-fill {
      position: absolute;
      right: 0;
      bottom: 0;
      left: 0;
      background:
        repeating-linear-gradient(180deg, rgba(0, 0, 0, 0.2) 0 4rpx, transparent 4rpx 11rpx),
        linear-gradient(180deg, #f8ffb0, $neon 35%, #24e676);
      box-shadow: 0 0 18rpx rgba(182, 255, 59, 0.8);
      transition: height 0.45s ease;
    }
  }

  .gauge-label {
    position: absolute;
    top: 50%;
    padding: 4rpx 12rpx;
    border-radius: 8rpx;
    background: rgba(26, 58, 32, 0.85);
    color: $neon;
    font-size: 20rpx;
    transform: translateY(-50%);
  }

  .gauge-label-left {
    left: 0;
  }

  .gauge-label-right {
    right: 0;
  }
}

.machine-foot {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: 18rpx 30rpx 0;

  .remaining-box {
    padding: 12rpx 22rpx;
    border: 2rpx solid rgba(182, 255, 59, 0.6);
    border-radius: 14rpx;
    background: rgba(5, 16, 9, 0.9);
    color: #eaffd9;
    font-size: 24rpx;
    box-shadow: inset 0 0 18rpx rgba(182, 255, 59, 0.12);

    .remaining-num {
      margin: 0 6rpx;
      color: $neon;
      font-size: 34rpx;
      font-weight: 700;
    }
  }

  .knob {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 150rpx;
    height: 150rpx;
    border: 8rpx solid rgba(255, 192, 82, 0.55);
    border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #ffd778, $orange 45%, #e06b08 100%);
    box-shadow:
      0 10rpx 0 #a94e04,
      0 0 34rpx rgba(255, 159, 26, 0.55);
    transition: transform 0.12s ease;

    &:active {
      transform: translateY(6rpx) scale(0.97);
    }

    &.disabled {
      opacity: 0.45;
    }

    .knob-inner {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 92rpx;
      height: 92rpx;
      border: 4rpx solid rgba(255, 246, 196, 0.7);
      border-radius: 50%;
      color: #3a1700;
      font-size: 38rpx;
      font-weight: 800;
    }
  }
}

.play-hint {
  margin: 10rpx 40rpx 0 0;
  color: rgba(234, 255, 217, 0.65);
  font-size: 22rpx;
  text-align: right;
}

.side-actions {
  position: absolute;
  top: 540rpx;
  right: 0;
  display: flex;
  flex-direction: column;
  gap: 12rpx;
  z-index: 2;

  .side-btn {
    width: 64rpx;
    padding: 16rpx 10rpx;
    border: 1rpx solid rgba(182, 255, 59, 0.38);
    border-right: none;
    border-radius: 16rpx 0 0 16rpx;
    background: rgba(11, 32, 18, 0.92);
    color: $neon;
    font-size: 20rpx;
    line-height: 1.35;
    text-align: center;
    writing-mode: vertical-rl;
  }
}

.tab-bar {
  display: flex;
  justify-content: center;
  gap: 70rpx;
  margin: 28rpx 0 18rpx;

  .tab {
    position: relative;
    padding: 10rpx 26rpx 12rpx;
    border-radius: 999rpx;
    color: rgba(222, 255, 205, 0.55);
    font-size: 28rpx;
    font-weight: 600;

    &.active {
      background: linear-gradient(90deg, #d8ff9a, $neon 60%, #4dff9b);
      box-shadow: 0 0 22rpx rgba(182, 255, 59, 0.42);
      color: #071007;
    }
  }
}

.prize-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 12rpx;
  padding-bottom: 20rpx;

  .prize-card {
    box-sizing: border-box;
    width: calc(33.333% - 8rpx);
    padding: 10rpx;
    border: 2rpx solid rgba(255, 255, 255, 0.72);
    border-radius: 18rpx;
    background: linear-gradient(160deg, rgba(21, 42, 26, 0.9), rgba(7, 17, 10, 0.94));
    box-shadow:
      0 0 0 1rpx rgba(182, 255, 59, 0.18),
      0 8rpx 18rpx rgba(0, 0, 0, 0.24);
  }

  .prize-image-wrap {
    position: relative;
    height: 190rpx;
    overflow: hidden;
    border-radius: 12rpx;
    background: radial-gradient(circle at 50% 35%, #1d512d, #07110b 78%);
  }

  .prize-image,
  .prize-placeholder {
    width: 100%;
    height: 100%;
  }

  .prize-placeholder {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 80rpx;
  }

  .grade-tag {
    position: absolute;
    top: 8rpx;
    left: 8rpx;
    padding: 4rpx 10rpx;
    border-radius: 8rpx;
    background: linear-gradient(90deg, rgba(255, 159, 26, 0.95), rgba(255, 210, 90, 0.95));
    color: #2a1600;
    font-size: 18rpx;
    font-weight: 700;
  }

  .qty-tag {
    position: absolute;
    top: 8rpx;
    right: 8rpx;
    padding: 2rpx 8rpx;
    border-radius: 8rpx;
    background: rgba(0, 0, 0, 0.55);
    color: $neon;
    font-size: 18rpx;
  }

  .prize-name {
    display: -webkit-box;
    overflow: hidden;
    margin-top: 10rpx;
    color: #f1ffe8;
    font-size: 22rpx;
    line-height: 1.3;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
  }

  .prize-meta {
    overflow: hidden;
    margin-top: 4rpx;
    color: rgba(214, 235, 202, 0.62);
    font-size: 18rpx;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.records-panel {
  min-height: 300rpx;
  padding: 8rpx 4rpx;

  .record-row {
    padding: 18rpx 4rpx;
    border-bottom: 1rpx solid rgba(182, 255, 59, 0.13);
  }

  .record-main,
  .record-sub {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16rpx;
  }

  .record-entries {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: #eaffd9;
    font-size: 24rpx;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .record-count {
    color: rgba(214, 235, 202, 0.6);
    font-size: 22rpx;
  }

  .record-sub {
    margin-top: 8rpx;
    color: rgba(214, 235, 202, 0.6);
    font-size: 20rpx;
  }

  .money {
    color: $orange;
  }
}

.empty-panel {
  width: 100%;
  padding: 80rpx 20rpx;
  color: rgba(214, 235, 202, 0.55);
  font-size: 26rpx;
  text-align: center;
}

.page-empty {
  margin-top: 120rpx;
}

.draw-bar {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 16rpx 22rpx calc(16rpx + env(safe-area-inset-bottom));
  border-top: 1rpx solid rgba(182, 255, 59, 0.22);
  background: rgba(4, 11, 6, 0.96);
  box-shadow: 0 -12rpx 40rpx rgba(0, 0, 0, 0.5);

  .draw-counts {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 8rpx;
  }

  .count-chip {
    min-width: 54rpx;
    padding: 10rpx 10rpx;
    border: 1rpx solid rgba(182, 255, 59, 0.3);
    border-radius: 12rpx;
    background: rgba(17, 38, 22, 0.85);
    color: #dfffd2;
    font-size: 22rpx;
    text-align: center;

    &.selected {
      border-color: $orange;
      background: radial-gradient(circle at 35% 25%, #ffd778, $orange 52%, #e06b08 100%);
      color: #2a1600;
      box-shadow: 0 0 18rpx rgba(255, 159, 26, 0.32);
    }

    &.disabled {
      opacity: 0.4;
    }
  }

  .draw-cta {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    gap: 8rpx;
    min-width: 168rpx;
    padding: 18rpx 14rpx;
    border-radius: 999rpx;
    background: radial-gradient(circle at 35% 25%, #ffd778, $orange 48%, #e06b08 100%);
    color: #2a1600;
    font-size: 26rpx;
    font-weight: 800;
    box-shadow: 0 6rpx 0 #a94e04;

    &.disabled {
      opacity: 0.45;
    }

    .cta-price {
      font-size: 20rpx;
    }
  }
}

.phase-mask {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  background: rgba(2, 7, 4, 0.82);
}

.phase-card {
  width: 100%;
  max-width: 520rpx;
  padding: 48rpx 30rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.4);
  border-radius: 28rpx;
  background: linear-gradient(160deg, #102a19, #06100a);
  text-align: center;

  .phase-egg {
    margin-bottom: 20rpx;
    font-size: 110rpx;
  }

  .shake {
    animation: shake 0.5s infinite;
  }

  .phase-text {
    color: #eaffd9;
    font-size: 28rpx;
  }

  .spinner {
    width: 44rpx;
    height: 44rpx;
    margin: 24rpx auto 0;
    border: 4rpx solid rgba(182, 255, 59, 0.2);
    border-top-color: $neon;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }
}

.result-card {
  width: 100%;
  max-width: 600rpx;
  max-height: 84vh;
  overflow-y: auto;
  padding: 34rpx 28rpx;
  border: 1rpx solid rgba(182, 255, 59, 0.4);
  border-radius: 28rpx;
  background: linear-gradient(160deg, #102a19, #06100a);
  text-align: center;

  .result-emoji {
    margin-bottom: 12rpx;
    font-size: 100rpx;
  }

  .result-title {
    margin-bottom: 20rpx;
    color: $neon;
    font-size: 38rpx;
    font-weight: 700;
  }

  .result-entries {
    display: flex;
    flex-direction: column;
    gap: 10rpx;
    margin-bottom: 20rpx;
  }

  .result-entry {
    display: flex;
    justify-content: center;
    gap: 12rpx;
    color: #f1ffe8;
    font-size: 26rpx;
  }

  .special-won {
    margin-bottom: 20rpx;
    padding: 16rpx;
    border: 1rpx dashed rgba(255, 159, 26, 0.6);
    border-radius: 14rpx;
    text-align: left;
  }

  .special-won-title {
    margin-bottom: 10rpx;
    color: $orange;
    font-size: 24rpx;
    font-weight: 600;
  }

  .special-won-row {
    display: flex;
    align-items: center;
    gap: 10rpx;
    padding: 6rpx 0;
    color: #f1ffe8;
    font-size: 22rpx;
    flex-wrap: wrap;
  }

  .special-progress {
    flex-basis: 100%;
    height: 8rpx;
    overflow: hidden;
    border-radius: 999rpx;
    background: rgba(182, 255, 59, 0.14);
  }

  .special-progress-fill {
    height: 100%;
    background: linear-gradient(90deg, $neon, #4dff9b);
  }

  .settled-tip,
  .result-thanks {
    margin-bottom: 20rpx;
    color: rgba(234, 255, 217, 0.7);
    font-size: 24rpx;
  }

  .result-actions {
    display: flex;
    gap: 16rpx;
  }

  .result-btn {
    flex: 1;
    padding: 18rpx 0;
    border: 1rpx solid rgba(182, 255, 59, 0.4);
    border-radius: 999rpx;
    color: $neon;
    font-size: 26rpx;

    &.primary {
      border-color: transparent;
      background: linear-gradient(90deg, #d8ff9a, $neon 60%, #4dff9b);
      color: #071007;
      font-weight: 700;
    }
  }
}

@keyframes shake {
  0% { transform: rotate(-8deg); }
  50% { transform: rotate(8deg); }
  100% { transform: rotate(-8deg); }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
