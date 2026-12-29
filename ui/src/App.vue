<script setup lang="ts">
import { NConfigProvider, NDialogProvider, NMessageProvider, NSelect, darkTheme, dateZhCN, useOsTheme, zhCN } from 'naive-ui'
import type { GlobalThemeOverrides } from 'naive-ui'
import { RouterLink, useRoute } from 'vue-router'
import { computed, onBeforeUnmount, watch, watchEffect } from 'vue'
import { useI18n, type Locale } from '@/i18n'
import { tokenRequired } from '@/api/client'
import InstanceBadge from '@/components/InstanceBadge.vue'
import TokenGate from '@/components/TokenGate.vue'
import TrafficPill from '@/components/TrafficPill.vue'
import { useTrafficStore } from '@/stores/traffic'

const osTheme = useOsTheme()
const isDark = computed(() => osTheme.value === 'dark')
const theme = computed(() => isDark.value ? darkTheme : null)
const route = useRoute()
const { locale, setLocale, t } = useI18n()
const traffic = useTrafficStore()

// naive-ui follows the same design tokens as the custom components: one accent,
// softer radii, and the system UI font with CJK fallbacks.
const fontFamily = 'Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif'
const fontFamilyMono = '"JetBrains Mono", "SF Mono", ui-monospace, Menlo, Consolas, monospace'
const themeOverrides = computed<GlobalThemeOverrides>(() => {
  const accent = isDark.value
    ? { primaryColor: '#60a5fa', primaryColorHover: '#93c5fd', primaryColorPressed: '#3b82f6', primaryColorSuppl: '#3b82f6' }
    : { primaryColor: '#2563eb', primaryColorHover: '#3b82f6', primaryColorPressed: '#1d4ed8', primaryColorSuppl: '#3b82f6' }
  return {
    common: {
      ...accent,
      fontFamily,
      fontFamilyMono,
      borderRadius: '8px',
      borderRadiusSmall: '6px',
      bodyColor: isDark.value ? '#0b1220' : '#f4f6fb',
      cardColor: isDark.value ? '#111a2e' : '#ffffff',
      modalColor: isDark.value ? '#111a2e' : '#ffffff',
      popoverColor: isDark.value ? '#16213a' : '#ffffff',
    },
    Card: { borderRadius: '14px' },
    Dialog: { borderRadius: '14px' },
    Button: { fontWeight: '500' },
  }
})

watch(tokenRequired, (required) => (required ? traffic.disconnect() : traffic.connect()), { immediate: true })
onBeforeUnmount(() => traffic.disconnect())

// Custom (non-naive-ui) elements read theme colors from CSS variables toggled
// on <html>, so they stay in sync with naive-ui's own dark theme even for
// teleported content (modals, popovers) that lives outside .app-shell.
watchEffect(() => {
  document.documentElement.classList.toggle('dark', isDark.value)
})

// naive-ui ships English texts by default; null keeps them.
const uiLocale = computed(() => locale.value === 'zh-CN' ? zhCN : null)
const uiDateLocale = computed(() => locale.value === 'zh-CN' ? dateZhCN : null)
watchEffect(() => {
  document.documentElement.lang = locale.value
})

const localeOptions = computed(() => [
  { label: t('app.english'), value: 'en' satisfies Locale },
  { label: t('app.chinese'), value: 'zh-CN' satisfies Locale },
])

const tabs = computed(() => [
  { label: t('app.tunnels'), to: '/tunnels' },
  { label: t('app.remotes'), to: '/remotes' },
  { label: t('app.keys'), to: '/keys' },
])

function switchLocale(next: Locale) {
  setLocale(next)
}
</script>

<template>
  <n-config-provider :theme="theme" :theme-overrides="themeOverrides" :locale="uiLocale" :date-locale="uiDateLocale">
    <n-dialog-provider>
    <n-message-provider>
      <TokenGate v-if="tokenRequired" />
      <div v-else class="app-shell">
        <header class="app-header">
          <div class="header-brand">
            <svg class="brand-icon" viewBox="0 0 64 64" fill="none" xmlns="http://www.w3.org/2000/svg">
              <defs>
                <linearGradient id="brandBg" x1="0" y1="0" x2="64" y2="64" gradientUnits="userSpaceOnUse">
                  <stop offset="0" stop-color="#3b82f6"/>
                  <stop offset="1" stop-color="#1d4ed8"/>
                </linearGradient>
              </defs>
              <rect x="0" y="0" width="64" height="64" rx="14" fill="url(#brandBg)"/>
              <path d="M28 25 C 28 36 36 28 36 39" stroke="#ffffff" stroke-width="3.5" fill="none" stroke-linecap="round"/>
              <circle cx="28" cy="25" r="2.7" fill="#ffffff"/>
              <circle cx="36" cy="39" r="2.7" fill="#ffffff"/>
              <rect x="10" y="14" width="20" height="13" rx="3" fill="#ffffff"/>
              <circle cx="14.5" cy="20.5" r="1.6" fill="#2563eb"/>
              <rect x="34" y="37" width="20" height="13" rx="3" fill="#ffffff"/>
              <circle cx="49.5" cy="43.5" r="1.6" fill="#2563eb"/>
            </svg>
            <span class="brand-name">{{ t('app.brand') }}</span>
          </div>
          <nav class="header-nav">
            <RouterLink
              v-for="tab in tabs"
              :key="tab.to"
              :to="tab.to"
              class="nav-tab"
              :class="{ active: route.path === tab.to }"
            >{{ tab.label }}</RouterLink>
          </nav>
          <TrafficPill />
          <InstanceBadge />
          <n-select
            class="locale-switcher"
            size="small"
            :value="locale"
            :options="localeOptions"
            :consistent-menu-width="false"
            :clearable="false"
            @update:value="switchLocale"
          />
        </header>
        <main class="app-content">
          <RouterView />
        </main>
        <nav class="bottom-nav" :aria-label="t('app.navigation')">
          <RouterLink
            v-for="tab in tabs"
            :key="tab.to"
            :to="tab.to"
            class="bottom-tab"
            :class="{ active: route.path === tab.to }"
          >{{ tab.label }}</RouterLink>
        </nav>
      </div>
    </n-message-provider>
    </n-dialog-provider>
  </n-config-provider>
</template>

<style>
:root {
  --color-bg: #f4f6fb;
  --color-surface: #ffffff;
  --color-surface-alt: #f8fafc;
  --color-surface-hover: #f1f5f9;
  --color-border: #e2e8f0;
  --color-border-strong: #cbd5e1;
  --color-text: #1e293b;
  --color-text-secondary: #475569;
  --color-text-tertiary: #64748b;
  --color-text-muted: #94a3b8;
  --color-accent: #2563eb;
  --color-accent-strong: #1d4ed8;
  --color-accent-bg: #eff6ff;
  --color-accent-border: #bfdbfe;
  --color-danger: #dc2626;
  --color-shadow-soft: rgba(0, 0, 0, 0.06);
  --color-shadow-medium: rgba(15, 23, 42, 0.14);
  --color-shadow-strong: rgba(15, 23, 42, 0.18);
  --color-overlay: rgba(255, 255, 255, 0.85);
  --color-divider-soft: rgba(15, 23, 42, 0.06);

  --color-tag-blue-bg: #dbeafe;
  --color-tag-blue-text: #1d4ed8;
  --color-tag-pink-bg: #fce7f3;
  --color-tag-pink-text: #9d174d;
  --color-tag-purple-bg: #ede9fe;
  --color-tag-purple-text: #6d28d9;

  /* A running tunnel is coloured by direction: -L keeps the familiar green,
     -R is violet. Error and stopped stay direction-blind — being down always
     outranks which way the forward points. */
  --color-state-running-bg: #f0fdf4;
  --color-state-running-border: #22c55e;
  --color-state-running-reverse-bg: #faf5ff;
  --color-state-running-reverse-border: #a855f7;
  --color-state-error-bg: #fef2f2;
  --color-state-error-border: #ef4444;
  --color-state-stopped-bg: #f8fafc;
  --color-state-stopped-border: #cbd5e1;
  --color-state-stopped-dot: #94a3b8;

  --color-node-remote-bg: #eff6ff;
  --color-node-remote-border: rgba(37, 99, 235, 0.9);
  --color-node-target-bg: #faf5ff;
  --color-node-target-border: #7c3aed;
  --color-node-target-text: #4c1d95;
  --color-node-target-text-strong: #5b21b6;

  --color-flow-from: #f8fafc;
  --color-flow-to: #f1f5f9;
  --color-flow-grid: #e2e8f0;

  /* Direction identity for cards and charts: "access a remote service" (-L)
     is emerald, "publish a local service" (-R) violet — the same hues the
     topology uses for running tunnels. */
  --color-dir-local: #10b981;
  --color-dir-local-soft: #d1fae5;
  --color-dir-local-text: #047857;
  --color-dir-remote: #8b5cf6;
  --color-dir-remote-soft: #ede9fe;
  --color-dir-remote-text: #6d28d9;

  --font-mono: "JetBrains Mono", "SF Mono", ui-monospace, Menlo, Consolas, monospace;
}

:root.dark {
  --color-bg: #0b1220;
  --color-surface: #111a2e;
  --color-surface-alt: #16213a;
  --color-surface-hover: #1c2a47;
  --color-border: #243352;
  --color-border-strong: #475569;
  --color-text: #e2e8f0;
  --color-text-secondary: #cbd5e1;
  --color-text-tertiary: #94a3b8;
  --color-text-muted: #64748b;
  --color-accent: #3b82f6;
  --color-accent-strong: #60a5fa;
  --color-accent-bg: #1e3a5f;
  --color-accent-border: #2563eb;
  --color-danger: #f87171;
  --color-shadow-soft: rgba(0, 0, 0, 0.35);
  --color-shadow-medium: rgba(0, 0, 0, 0.5);
  --color-shadow-strong: rgba(0, 0, 0, 0.6);
  --color-overlay: rgba(30, 41, 59, 0.85);
  --color-divider-soft: rgba(255, 255, 255, 0.08);

  --color-tag-blue-bg: #1e3a5f;
  --color-tag-blue-text: #93c5fd;
  --color-tag-pink-bg: #4a1942;
  --color-tag-pink-text: #f9a8d4;
  --color-tag-purple-bg: #3b2e63;
  --color-tag-purple-text: #c4b5fd;

  --color-state-running-bg: #12261a;
  --color-state-running-border: #22c55e;
  --color-state-running-reverse-bg: #241a33;
  --color-state-running-reverse-border: #a855f7;
  --color-state-error-bg: #391414;
  --color-state-error-border: #ef4444;
  --color-state-stopped-bg: #1e293b;
  --color-state-stopped-border: #475569;
  --color-state-stopped-dot: #94a3b8;

  --color-node-remote-bg: #1e3a5f;
  --color-node-remote-border: rgba(96, 165, 250, 0.9);
  --color-node-target-bg: #2e2350;
  --color-node-target-text: #ddd6fe;
  --color-node-target-text-strong: #c4b5fd;
  --color-node-target-border: #a78bfa;

  --color-flow-from: #1a2436;
  --color-flow-to: #111827;
  --color-flow-grid: #334155;

  --color-dir-local: #34d399;
  --color-dir-local-soft: rgba(16, 185, 129, 0.16);
  --color-dir-local-text: #6ee7b7;
  --color-dir-remote: #a78bfa;
  --color-dir-remote-soft: rgba(139, 92, 246, 0.18);
  --color-dir-remote-text: #c4b5fd;
}

*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
html, body { height: 100%; }
body {
  font-family: Inter, -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
  background: var(--color-bg);
  color: var(--color-text);
  -webkit-font-smoothing: antialiased;
}

.app-shell {
  display: flex;
  flex-direction: column;
  height: 100vh;
  height: 100dvh;
}

.app-header {
  display: flex;
  align-items: center;
  padding: 0 24px;
  height: 52px;
  background: var(--color-surface);
  border-bottom: 1px solid var(--color-border);
  box-shadow: 0 1px 3px var(--color-shadow-soft);
  flex-shrink: 0;
  gap: 24px;
}

.header-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  user-select: none;
}

.brand-icon { width: 28px; height: 28px; flex-shrink: 0; }
.brand-name { font-weight: 700; font-size: 14px; color: var(--color-text); letter-spacing: -0.01em; white-space: nowrap; }

.header-nav {
  display: flex;
  align-items: center;
  height: 100%;
  gap: 0;
  flex: 1;
}

.nav-tab {
  display: inline-flex;
  align-items: center;
  padding: 0 18px;
  height: 52px;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--color-text-tertiary);
  text-decoration: none;
  border-bottom: 2px solid transparent;
  transition: color 0.15s, border-color 0.15s;
  white-space: nowrap;
}

.nav-tab:hover { color: var(--color-text-secondary); }
.nav-tab.active { color: var(--color-accent); border-bottom-color: var(--color-accent); }

.locale-switcher {
  width: 96px;
  flex-shrink: 0;
}

.app-content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.bottom-nav { display: none; }

/* Phone layout: the header keeps brand + live traffic, navigation moves to a
   thumb-reachable bar at the bottom. */
@media (max-width: 640px) {
  .app-header { padding: 0 16px; gap: 10px; }
  .header-nav, .brand-name { display: none; }
  .locale-switcher { width: 76px; }
  .header-brand { flex: 1; }
  .bottom-nav {
    display: flex;
    flex-shrink: 0;
    background: var(--color-surface);
    border-top: 1px solid var(--color-border);
    padding-bottom: env(safe-area-inset-bottom);
  }
  .bottom-tab {
    flex: 1;
    text-align: center;
    padding: 12px 0;
    font-size: 13px;
    font-weight: 500;
    color: var(--color-text-tertiary);
    text-decoration: none;
  }
  .bottom-tab.active { color: var(--color-accent); font-weight: 600; }
}
</style>
