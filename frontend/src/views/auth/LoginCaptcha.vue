<template>
  <t-form-item :label="$t('auth.captcha')" name="captchaCode">
    <div class="captcha-field">
      <t-input class="captcha-input" :model-value="modelValue" :placeholder="$t('auth.captchaPlaceholder')" size="large"
        autocomplete="off" :disabled="disabled" @update:model-value="emit('update:modelValue', $event)"
        @enter="emit('submit')" />
      <button type="button" class="captcha-refresh" :disabled="disabled || loading"
        :aria-label="$t('auth.captchaRefresh')" :title="$t('auth.captchaRefresh')" @click="refresh">
        <img v-if="image" :src="image" :alt="$t('auth.captchaImage')" />
        <span v-else-if="failed">{{ $t('auth.captchaUnavailable') }}</span>
        <t-icon v-else name="loading" aria-hidden="true" />
      </button>
    </div>
  </t-form-item>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getLoginCaptcha } from '@/api/auth'

defineProps<{ modelValue: string; disabled: boolean }>()
const emit = defineEmits<{
  'update:modelValue': [value: string]
  change: [id: string]
  submit: []
}>()

const image = ref('')
const failed = ref(false)
const loading = ref(false)
let requestNumber = 0

async function refresh() {
  const current = ++requestNumber
  loading.value = true
  failed.value = false
  image.value = ''
  emit('change', '')
  emit('update:modelValue', '')
  try {
    const captcha = await getLoginCaptcha()
    if (current !== requestNumber) return
    if (!captcha.id || !/^data:image\/png;base64,[A-Za-z0-9+/=]+$/.test(captcha.image)) {
      throw new Error('Invalid captcha response')
    }
    image.value = captcha.image
    emit('change', captcha.id)
  } catch {
    if (current === requestNumber) failed.value = true
  } finally {
    if (current === requestNumber) loading.value = false
  }
}

onMounted(refresh)
defineExpose({ refresh })
</script>

<style scoped lang="less">
.captcha-field {
  display: flex;
  width: 100%;
  gap: 10px;
  align-items: stretch;
}

.captcha-input {
  flex: 1 1 0;
  min-width: 0;
}

.captcha-input :deep(.t-input) {
  min-width: 0;
}

.captcha-refresh {
  width: 122px;
  min-height: 45px;
  flex: none;
  padding: 0;
  overflow: hidden;
  color: #305a7d;
  background: #e9f4ff;
  border: 1px solid #cadcec;
  border-radius: 8px;
  cursor: pointer;
  font: inherit;
  font-size: 11px;
  line-height: 1.35;
}

.captcha-refresh:hover:not(:disabled) {
  border-color: #2775bf;
  background: #dcefff;
}

.captcha-refresh:focus-visible {
  outline: 2px solid #52a8e9;
  outline-offset: 2px;
}

.captcha-refresh:disabled {
  cursor: wait;
  opacity: .7;
}

.captcha-refresh img {
  display: block;
  width: 100%;
  height: 43px;
  object-fit: fill;
}

.captcha-refresh span {
  display: block;
  padding: 4px;
}

@media (max-width: 380px) {
  .captcha-refresh { width: 104px; }
}
</style>
