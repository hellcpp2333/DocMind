<script setup lang="ts">
// 卡片：白色纸面 + 1px 分隔；required: bg-white rounded-lg。
defineProps<{ clickable?: boolean }>()
</script>

<template>
  <div
    :class="[
      'rounded-lg border border-gray-200 bg-white transition-colors duration-150 ease-out dark:border-white/10 dark:bg-[#202020]',
      clickable && 'cursor-pointer hover:bg-gray-50 dark:hover:bg-[#252525]',
    ]"
  >
    <slot />
  </div>
</template>
