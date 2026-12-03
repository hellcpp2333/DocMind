<script setup lang="ts">
import { useToast } from '@/composables/useToast'

const { items, dismiss } = useToast()
</script>

<template>
  <Teleport to="body">
    <div class="pointer-events-none fixed right-4 top-4 z-[60] flex flex-col gap-2">
      <div
        v-for="item in items"
        :key="item.id"
        :class="[
          'pointer-events-auto rounded-md border bg-white px-4 py-2 text-sm text-[#37352f] transition-colors duration-150 ease-out dark:bg-[#202020] dark:text-[#e9e9e7]',
          item.kind === 'error' && 'border-[#eb5757]/50',
          item.kind === 'success' && 'border-[#0f7b6c]/50',
          item.kind === 'info' && 'border-gray-200 dark:border-white/10',
        ]"
        role="status"
        @click="dismiss(item.id)"
      >
        {{ item.message }}
      </div>
    </div>
  </Teleport>
</template>
