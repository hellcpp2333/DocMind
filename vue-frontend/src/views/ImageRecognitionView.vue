<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import { recognizeImage } from '@/api/image'
import { ApiError } from '@/types/api'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const toast = useToast()
const file = ref<File | null>(null)
const result = ref('')
const loading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  file.value = input.files?.[0] ?? null
  result.value = ''
}

async function submit() {
  if (!file.value) {
    toast.error('请选择图片')
    return
  }
  loading.value = true
  try {
    const res = await recognizeImage(file.value)
    result.value = res.class_name ?? '未识别'
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '识别失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <header class="nv-panel flex items-center gap-4 px-6 py-3">
      <AppButton variant="ghost" @click="router.push('/menu')">← 返回</AppButton>
      <h1 class="text-xl font-semibold text-gray-900 dark:text-[#e9e9e7]">图像识别</h1>
    </header>
    <main class="flex flex-1 items-center justify-center p-6">
      <AppCard class="w-full max-w-md p-6">
        <label class="flex flex-col gap-2 text-sm text-gray-600 dark:text-[#9b9a97]">
          选择图片
          <input ref="fileInput" type="file" accept="image/*" class="text-sm text-gray-600 dark:text-[#9b9a97]" @change="onFileChange" />
        </label>
        <div class="mt-4 flex items-center gap-3">
          <AppButton :disabled="loading || !file" @click="submit">{{ loading ? '识别中…' : '开始识别' }}</AppButton>
          <span v-if="result" class="font-mono text-sm text-[#2eaadc]">{{ result }}</span>
        </div>
      </AppCard>
    </main>
  </div>
</template>
