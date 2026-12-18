<template>
  <span class="product-brand" :class="{ 'product-brand--workspace': workspace }">
    <img src="/lorepier-app.svg" alt="" width="24" height="24" />
    <span>LorePier</span>
  </span>
</template>

<script setup lang="ts">
defineProps<{ workspace?: boolean }>()
</script>

<style scoped>
.product-brand {
  display: inline-flex;
  min-width: 0;
  align-items: center;
  gap: 0.4em;
  color: var(--td-text-color-primary);
  font-size: var(--product-brand-font-size, 16px);
  font-weight: 700;
  line-height: 1.25;
  white-space: nowrap;
}

.product-brand img {
  width: 1.5em;
  height: 1.5em;
  flex: none;
  object-fit: contain;
}

.product-brand--workspace img {
  width: 24px;
  height: 36px;
}
</style>
