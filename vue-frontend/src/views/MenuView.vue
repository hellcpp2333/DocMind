<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppDialog from '@/components/ui/AppDialog.vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const logoutOpen = ref(false)

interface Entry {
  to: string
  title: string
  description: string
}

const entries: Entry[] = [
  { to: '/ai-chat', title: 'AI 聊天', description: '基于知识库的 RAG 对话' },
  { to: '/documents', title: '文档库', description: '上传文档并查看索引状态' },
  { to: '/image-recognition', title: '图像识别', description: '上传图片进行分类' },
]

function confirmLogout() {
  auth.clearToken()
  logoutOpen.value = false
  router.push('/login')
}
</script>

<template>
  <div class="flex h-full flex-col">
    <header class="nv-panel flex items-center justify-between px-6 py-3">
      <h1 class="text-xl font-semibold text-gray-900 dark:text-[#e9e9e7]">DocMind</h1>
      <AppButton variant="secondary" @click="logoutOpen = true">退出登录</AppButton>
    </header>
    <main class="flex flex-1 items-center justify-center p-6">
      <div class="grid w-full max-w-3xl gap-4 md:grid-cols-3">
        <AppCard v-for="entry in entries" :key="entry.to" clickable class="group p-6" @click="router.push(entry.to)">
          <div class="flex items-start justify-between">
            <h3 class="text-lg font-semibold text-gray-900 dark:text-[#e9e9e7]">{{ entry.title }}</h3>
            <span class="opacity-0 transition-opacity duration-150 group-hover:opacity-100" aria-hidden="true">⋮⋮</span>
          </div>
          <p class="mt-2 text-sm text-gray-600 dark:text-[#9b9a97]">{{ entry.description }}</p>
        </AppCard>
      </div>
    </main>
    <AppDialog :open="logoutOpen" title="退出登录" @confirm="confirmLogout" @cancel="logoutOpen = false">确定要退出当前账号吗？</AppDialog>
  </div>
</template>
