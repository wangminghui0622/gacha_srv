<template>
  <div class="special-prize-panel">
    <div class="special-title">特别赏配置：</div>
    <div class="special-row">
      <a-select v-model:value="draft.settlementType" :options="settlementOptions" style="width: 130px" />
      <a-select v-model:value="draft.rewardType" :options="rewardOptions" style="width: 90px" />
      <a-input-number
        v-if="draft.rewardType === 'cash'"
        v-model:value="draft.cashYuan"
        :min="0"
        :precision="2"
        :controls="false"
        placeholder="金额"
        style="width: 100px"
      />
      <a-input-number
        v-else-if="draft.rewardType === 'points'"
        v-model:value="draft.pointsAmount"
        :min="0"
        :precision="0"
        :controls="false"
        placeholder="积分"
        style="width: 100px"
      />
      <a-input
        v-else
        v-model:value="draft.couponTemplateNo"
        placeholder="优惠券模板号"
        style="width: 140px"
      />
      <a-input v-model:value="draft.name" placeholder="名称（可选）" style="width: 120px" />
      <a-button @click="emit('add')">添加特别赏</a-button>
    </div>
    <div class="special-hint">满车赏需至少一个普通条目和一个结算奖。</div>
  </div>
</template>

<script setup lang="ts">
export interface FullCarSpecialDraft {
  kind: string
  settlementType: number
  rewardType: string
  cashYuan: number
  pointsAmount: number
  couponTemplateNo: string
  luckyStage: number
  name: string
}

const draft = defineModel<FullCarSpecialDraft>('draft', { required: true })
defineProps<{
  settlementOptions: Array<{ label: string; value: number }>
  rewardOptions: Array<{ label: string; value: string }>
}>()
const emit = defineEmits<{ add: [] }>()
</script>

<style scoped>
.special-prize-panel {
  margin-top: 10px;
  padding: 10px 12px;
  border: 1px dashed #c7d2e4;
  border-radius: 6px;
  background: #f7f9fc;
}

.special-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.special-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.special-hint {
  margin-top: 6px;
  color: #8a94a6;
  font-size: 12px;
}
</style>
