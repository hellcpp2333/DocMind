<script setup lang="ts">
import { RouterView } from 'vue-router'
import ToastHost from '@/components/ui/ToastHost.vue'
import { useThemeStore } from '@/stores/theme'

const theme = useThemeStore()
</script>

<template>
  <div class="h-full">
    <RouterView />
    <ToastHost />
    <button
      class="fixed bottom-4 right-4 rounded-md border border-gray-200 bg-white px-3 py-1.5 text-xs text-gray-600 hover:bg-gray-100 transition-colors duration-150 ease-out dark:border-white/10 dark:bg-[#202020] dark:text-[#9b9a97] dark:hover:bg-[#2f2f2f]"
      type="button"
      :aria-label="theme.mode === 'dark' ? '切换到亮色' : '切换到暗色'"
      @click="theme.toggle"
    >
      {{ theme.mode === 'dark' ? '亮色' : '暗色' }}
    </button>
  </div>
</template>
