<script setup lang="ts">
// 按钮：Notion 克制触感，hover 仅背景变化，无浮起无缩放。
// required: rounded-md text-sm font-medium hover:bg-gray-100 transition-colors duration-150。
withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost'
    type?: 'button' | 'submit'
    disabled?: boolean
  }>(),
  { variant: 'primary', type: 'button', disabled: false },
)
</script>

<template>
  <button
    :type="type"
    :disabled="disabled"
    :class="[
      'rounded-md px-3 py-1.5 text-sm font-medium hover:bg-gray-100 active:bg-[#e3e1db] transition-colors duration-150 ease-out disabled:cursor-not-allowed disabled:opacity-40 dark:hover:bg-[#2f2f2f] dark:active:bg-[#353535]',
      variant === 'primary' && 'bg-blue-50 text-[#2383e2] dark:bg-[#2eaadc]/15 dark:text-[#4da3d4]',
      variant === 'secondary' && 'bg-gray-100 text-gray-700 dark:bg-[#2f2f2f] dark:text-[#9b9a97]',
      variant === 'ghost' && 'bg-transparent text-gray-600 dark:text-[#9b9a97]',
    ]"
  >
    <slot />
  </button>
</template>
