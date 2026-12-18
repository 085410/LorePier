<template>
  <t-icon v-if="type === 'knowledge' || type === 'agent' || type === 'organization'" class="resource-icon"
    :name="glyphs[type]" :size="`${size}px`" aria-hidden="true" />
  <span v-else class="resource-icon resource-icon--asset" :class="`resource-icon--${type}`" aria-hidden="true" :style="iconStyle" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import artifactIcon from '@/assets/img/artifact.svg'
import toolboxIcon from '@/assets/img/toolbox.svg'

const props = withDefaults(defineProps<{
  type: 'knowledge' | 'agent' | 'artifact' | 'organization' | 'toolbox'
  size?: number
}>(), { size: 20 })

const glyphs = {
  knowledge: 'book-open',
  agent: 'robot',
  organization: 'system-sum',
}
const assetIcons = { artifact: artifactIcon, toolbox: toolboxIcon }
const iconStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  maskImage: `url("${assetIcons[props.type as keyof typeof assetIcons]}")`,
}))
</script>

<style scoped>
.resource-icon {
  display: inline-block;
  flex-shrink: 0;
  vertical-align: middle;
}

.resource-icon--asset {
  background-color: currentColor;
  mask-repeat: no-repeat;
  mask-position: center;
  mask-size: contain;
}
</style>
