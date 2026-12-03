<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { login } from '@/api/auth'
import { ApiError } from '@/types/api'
import { useAuthStore } from '@/stores/auth'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const auth = useAuthStore()
const toast = useToast()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function submit() {
  if (!username.value.trim() || !password.value) {
    toast.error('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await login(username.value.trim(), password.value)
    if (!res.token) throw new ApiError(500, '登录响应缺少 token')
    auth.setToken(res.token)
    router.push('/menu')
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '登录失败，请稍后重试')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="flex h-full items-center justify-center p-4">
    <section class="w-full max-w-sm rounded-lg border border-gray-200 bg-white p-8 dark:border-white/10 dark:bg-[#202020]">
      <h1 class="text-2xl font-semibold text-gray-900 dark:text-[#e9e9e7]">DocMind</h1>
      <p class="mt-1 text-sm text-gray-600 dark:text-[#9b9a97]">登录以使用知识库与对话</p>
      <form class="mt-6 flex flex-col gap-5" @submit.prevent="submit">
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          用户名
          <AppInput v-model="username" placeholder="手机号或用户名" autocomplete="username" />
        </label>
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          密码
          <AppInput v-model="password" type="password" placeholder="密码" autocomplete="current-password" />
        </label>
        <AppButton type="submit" :disabled="loading">{{ loading ? '登录中…' : '登录' }}</AppButton>
      </form>
      <p class="mt-4 text-sm text-gray-600 dark:text-[#9b9a97]">
        没有账号？
        <RouterLink to="/register" class="text-[#2eaadc] hover:text-[#2383e2] hover:underline">注册</RouterLink>
      </p>
    </section>
  </main>
</template>
