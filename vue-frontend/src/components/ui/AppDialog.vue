<script setup lang="ts">
// 轻量确认对话框：遮罩 + 居中面板，无动画。
defineProps<{ open: boolean; title: string }>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="fixed inset-0 z-50 flex items-center justify-center bg-black/30" @click.self="emit('cancel')">
      <div class="w-80 rounded-lg border border-gray-200 bg-white p-5 dark:border-white/10 dark:bg-[#202020]" role="dialog" aria-modal="true">
        <h3 class="text-base font-semibold text-gray-900 dark:text-[#e9e9e7]">{{ title }}</h3>
        <p class="mt-2 text-sm text-gray-600 dark:text-[#9b9a97]"><slot /></p>
        <div class="mt-5 flex justify-end gap-2">
          <button class="rounded-md bg-transparent px-3 py-1.5 text-sm font-medium text-gray-600 hover:bg-gray-100 transition-colors duration-150 ease-out dark:text-[#9b9a97] dark:hover:bg-[#2f2f2f]" @click="emit('cancel')">取消</button>
          <button class="rounded-md bg-blue-50 px-3 py-1.5 text-sm font-medium text-[#2383e2] hover:bg-gray-100 transition-colors duration-150 ease-out dark:bg-[#2eaadc]/15 dark:text-[#4da3d4] dark:hover:bg-[#2f2f2f]" @click="emit('confirm')">确定</button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
