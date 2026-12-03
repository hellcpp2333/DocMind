<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppInput from '@/components/ui/AppInput.vue'
import { register, requestCaptcha } from '@/api/auth'
import { ApiError } from '@/types/api'
import { useToast } from '@/composables/useToast'

const router = useRouter()
const toast = useToast()

const email = ref('')
const captcha = ref('')
const password = ref('')
const confirm = ref('')
const cooldown = ref(0)
const sending = ref(false)
const submitting = ref(false)

let timer: number | undefined

const captchaLabel = computed(() => (cooldown.value > 0 ? `${cooldown.value}s 后重发` : '获取验证码'))
const passwordMismatch = computed(() => confirm.value !== '' && confirm.value !== password.value)

async function sendCaptcha() {
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.value)) {
    toast.error('请输入有效邮箱')
    return
  }
  sending.value = true
  try {
    await requestCaptcha(email.value.trim())
    toast.success('验证码已发送')
    cooldown.value = 60
    window.clearInterval(timer)
    timer = window.setInterval(() => {
      cooldown.value -= 1
      if (cooldown.value <= 0) window.clearInterval(timer)
    }, 1000)
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '验证码发送失败')
  } finally {
    sending.value = false
  }
}

async function submit() {
  if (!email.value || !captcha.value || !password.value) {
    toast.error('请完整填写注册信息')
    return
  }
  if (passwordMismatch.value) {
    toast.error('两次密码不一致')
    return
  }
  submitting.value = true
  try {
    await register(email.value.trim(), captcha.value, password.value)
    toast.success('注册成功，请登录')
    router.push('/login')
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '注册失败')
  } finally {
    submitting.value = false
  }
}

onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <main class="flex h-full items-center justify-center p-4">
    <section class="w-full max-w-sm rounded-lg border border-gray-200 bg-white p-8 dark:border-white/10 dark:bg-[#202020]">
      <h1 class="text-2xl font-semibold text-gray-900 dark:text-[#e9e9e7]">注册</h1>
      <form class="mt-6 flex flex-col gap-5" @submit.prevent="submit">
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          邮箱
          <AppInput v-model="email" type="email" placeholder="name@example.com" autocomplete="email" />
        </label>
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          验证码
          <div class="flex items-end gap-2">
            <AppInput v-model="captcha" placeholder="6 位验证码" />
            <AppButton variant="secondary" :disabled="cooldown > 0 || sending" @click="sendCaptcha">{{ captchaLabel }}</AppButton>
          </div>
        </label>
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          密码
          <AppInput v-model="password" type="password" placeholder="至少 6 位" autocomplete="new-password" />
        </label>
        <label class="flex flex-col gap-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          确认密码
          <AppInput v-model="confirm" type="password" placeholder="再次输入密码" autocomplete="new-password" />
          <span v-if="passwordMismatch" class="text-xs text-[#eb5757]">两次密码不一致</span>
        </label>
        <AppButton type="submit" :disabled="submitting">{{ submitting ? '注册中…' : '注册' }}</AppButton>
      </form>
      <p class="mt-4 text-sm text-gray-600 dark:text-[#9b9a97]">
        已有账号？
        <RouterLink to="/login" class="text-[#2eaadc] hover:text-[#2383e2] hover:underline">登录</RouterLink>
      </p>
    </section>
  </main>
</template>
