<script setup lang="ts">
defineProps<{
  eyebrow?: string
  title: string
  description?: string
}>()
</script>

<template>
  <header class="page-head">
    <div class="page-head__text">
      <p v-if="eyebrow" class="page-head__eyebrow">{{ eyebrow }}</p>
      <h1 class="page-head__title">{{ title }}</h1>
      <p v-if="description" class="page-head__desc">{{ description }}</p>
    </div>
    <div v-if="$slots.actions" class="page-head__actions">
      <slot name="actions" />
    </div>
  </header>
</template>

<style scoped>
.page-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  justify-content: space-between;
  gap: 14px 24px;
  margin-bottom: 20px;
}

.page-head__text {
  min-width: 0;
}

.page-head__eyebrow {
  margin-bottom: 6px;
  color: #1f7a70;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.18em;
}

.page-head__title {
  color: #0f2134;
  font-size: 24px;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: -0.01em;
}

.page-head__desc {
  max-width: 760px;
  margin-top: 6px;
  color: #607486;
  font-size: 13px;
  line-height: 1.7;
}

.page-head__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

@media (max-width: 640px) {
  .page-head__title {
    font-size: 21px;
  }
}
</style>
