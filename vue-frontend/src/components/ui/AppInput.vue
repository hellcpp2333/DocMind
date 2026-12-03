<script setup lang="ts">
// 输入框：Notion 下划线式聚焦；required 类见下方 class。
const model = defineModel<string>({ default: '' })
withDefaults(defineProps<{ type?: string; placeholder?: string; disabled?: boolean }>(), {
  type: 'text',
  placeholder: '',
  disabled: false,
})
</script>

<template>
  <input
    v-model="model"
    :type="type"
    :placeholder="placeholder"
    :disabled="disabled"
    class="w-full border-0 border-b-2 border-b-transparent border-transparent rounded-none bg-transparent px-1 py-1.5 text-sm text-gray-900 placeholder-gray-400 transition-all duration-150 ease-out focus:border-b-[#2383e2] focus:border-b-2 focus:outline-none disabled:opacity-40 dark:border-b-transparent dark:text-[#e9e9e7] dark:placeholder-[#6f6e69] dark:focus:border-b-[#4da3d4]"
  />
</template>
