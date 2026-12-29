<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NInput } from 'naive-ui'
import { submitToken } from '@/api/client'
import { useI18n } from '@/i18n'

// Shown when the service did not hand this browser its access token, which it
// only does for browsers opened directly on the machine it runs on.
const { t } = useI18n()
const token = ref('')
const busy = ref(false)
const failed = ref(false)

async function submit() {
  if (!token.value.trim()) return
  busy.value = true
  failed.value = !(await submitToken(token.value.trim()))
  busy.value = false
}
</script>

<template>
  <main class="gate">
    <form class="panel" @submit.prevent="submit">
      <h1>{{ t('gate.title') }}</h1>
      <p>{{ t('gate.body') }}</p>
      <n-input v-model:value="token" type="password" show-password-on="click" :placeholder="t('gate.placeholder')" :status="failed ? 'error' : undefined" :input-props="{ autocomplete: 'off' }" />
      <p v-if="failed" class="error" role="alert">{{ t('gate.rejected') }}</p>
      <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!token.trim()">{{ t('gate.submit') }}</n-button>
    </form>
  </main>
</template>

<style scoped>
.gate { min-height: 100vh; min-height: 100dvh; display: flex; align-items: center; justify-content: center; padding: 16px; }
.panel {
  width: 100%; max-width: 400px; display: flex; flex-direction: column; gap: 14px; padding: 24px;
  border-radius: 14px; background: var(--color-surface); border: 1px solid var(--color-border);
}
h1 { font-size: 17px; font-weight: 650; }
p { font-size: 13px; line-height: 1.6; color: var(--color-text-secondary); overflow-wrap: anywhere; }
.error { color: var(--color-danger); }
</style>
