<template>
  <a-form-item label="回合数" required>
    <a-input-number v-model:value="config.roundsPerPurchase" :min="1" :max="100" :precision="0" style="width: 100%" />
  </a-form-item>
  <a-form-item label="每回合最大碰数" required>
    <a-input-number v-model:value="config.maxPairCount" :min="1" :max="27" :precision="0" style="width: 100%" />
    <div class="field-hint">总碰数上限：{{ config.roundsPerPurchase * config.maxPairCount }}</div>
  </a-form-item>
</template>

<script setup lang="ts">
const config = defineModel<{ roundsPerPurchase: number; maxPairCount: number }>({ required: true })
</script>

<style scoped>
.field-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: #8a94a6;
}
</style>
