<script setup lang="ts">
import useStore from '@/store'
import useTheme from '@/hooks/useTheme.ts'
import { useI18n } from 'vue-i18n'

const store = useStore()
const { t } = useI18n()

const { switchDark } = useTheme()

function themeChange() {
  switchDark()
}
const dark = computed(() => store.theme.dark)
</script>

<template>
    <button class="am-topbar-action" type="button" :aria-label="dark ? t('common.switchLightTheme') : t('common.switchDarkTheme')" @click="themeChange">
        <svg-icon :icon-class="dark ? 'sunny' : 'moon'" size="14px" />
    </button>
</template>

<style scoped lang="scss">
</style>
