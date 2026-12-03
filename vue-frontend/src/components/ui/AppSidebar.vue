<script setup lang="ts">
// 侧边栏：纸面底色 + 右侧 1px 分隔，内容由插槽决定。
defineProps<{ width?: string }>()
</script>

<template>
  <aside class="nv-sidebar flex h-full shrink-0 flex-col" :style="{ width: width ?? '240px' }">
    <slot />
  </aside>
</template>
