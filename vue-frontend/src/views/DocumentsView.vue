<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import { listDocuments, queryDocument, uploadDocuments } from '@/api/document'
import { ApiError, type DocumentInfo } from '@/types/api'
import { useToast } from '@/composables/useToast'
import { useDocumentsStore } from '@/stores/documents'

const router = useRouter()
const toast = useToast()
const documentsStore = useDocumentsStore()

const ACCEPTED = ['.txt', '.md', '.csv', '.html', '.pdf', '.docx', '.pptx', '.xlsx']
const MAX_FILE_BYTES = 10 * 1024 * 1024
const MAX_TOTAL_BYTES = 50 * 1024 * 1024
const POLL_INTERVAL_MS = 3000
const MAX_POLLS = 60

interface Row extends DocumentInfo {
  polls: number
}

const rows = ref<Row[]>([])
const pending = ref<File[]>([])
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const timers = new Map<string, number>()

function extOf(name: string): string {
  const idx = name.lastIndexOf('.')
  return idx >= 0 ? name.slice(idx).toLowerCase() : ''
}

function onFilesChange(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  const rejected: string[] = []
  const accepted: File[] = []
  for (const file of files) {
    if (!ACCEPTED.includes(extOf(file.name))) rejected.push(`${file.name}：不支持的格式`)
    else if (file.size > MAX_FILE_BYTES) rejected.push(`${file.name}：超过 10MB`)
    else accepted.push(file)
  }
  if (rejected.length) toast.error(rejected.join('；'))
  if (accepted.reduce((sum, f) => sum + f.size, 0) > MAX_TOTAL_BYTES) {
    toast.error('单次上传总大小不能超过 50MB')
    return
  }
  pending.value = accepted
  input.value = ''
}

function updateRow(id: string, patch: Partial<DocumentInfo>) {
  const row = rows.value.find((r) => r.document_id === id)
  if (row) Object.assign(row, patch)
}

// schedulePoll 每 3 秒查询一次，indexed/failed 或超过 60 次后停止。
function schedulePoll(documentId: string) {
  const timer = window.setTimeout(async () => {
    timers.delete(documentId)
    try {
      const res = await queryDocument(documentId)
      if (!res.document) return
      updateRow(documentId, res.document)
      const row = rows.value.find((r) => r.document_id === documentId)
      if (row) row.polls += 1
      if (res.document.status === 'indexed') documentsStore.upsert(res.document)
      if (res.document.status === 'processing' && (row?.polls ?? MAX_POLLS) < MAX_POLLS) schedulePoll(documentId)
      else if (res.document.status === 'processing') toast.error(`${res.document.file_name}：处理超时，请稍后重试`)
      else if (res.document.status === 'failed') toast.error(`${res.document.file_name}：${res.document.error ?? '处理失败'}`)
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : '查询文档状态失败')
    }
  }, POLL_INTERVAL_MS)
  timers.set(documentId, timer)
}

async function upload() {
  if (pending.value.length === 0) return
  uploading.value = true
  try {
    const res = await uploadDocuments(pending.value)
    const docs = res.documents ?? []
    rows.value = [...docs.map((d) => ({ ...d, polls: 0 })), ...rows.value]
    for (const doc of docs) {
      if (doc.status === 'indexed') documentsStore.upsert(doc)
      if (doc.status === 'processing') schedulePoll(doc.document_id)
      if (doc.status === 'failed') toast.error(`${doc.file_name}：${doc.error ?? '上传失败'}`)
    }
    pending.value = []
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '上传失败')
  } finally {
    uploading.value = false
  }
}

function statusText(status: string): string {
  switch (status) {
    case 'processing':
      return '处理中'
    case 'indexed':
      return '已索引'
    case 'failed':
      return '失败'
    default:
      return status
  }
}

function statusClass(status: string): string {
  if (status === 'indexed') return 'text-[#0f7b6c]'
  if (status === 'failed') return 'text-[#eb5757]'
  return 'text-[#2eaadc]'
}

// 挂载时拉取用户全部文档；processing 行恢复轮询。
onMounted(async () => {
  try {
    const res = await listDocuments()
    const docs = res.documents ?? []
    rows.value = docs.map((d) => ({ ...d, polls: 0 }))
    for (const doc of docs) {
      if (doc.status === 'indexed') documentsStore.upsert(doc)
      if (doc.status === 'processing') schedulePoll(doc.document_id)
    }
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '加载文档列表失败')
  }
})

onBeforeUnmount(() => {
  for (const timer of timers.values()) window.clearTimeout(timer)
  timers.clear()
})
</script>

<template>
  <div class="flex h-full flex-col">
    <header class="nv-panel flex items-center gap-4 px-6 py-3">
      <AppButton variant="ghost" @click="router.push('/menu')">← 返回</AppButton>
      <h1 class="text-xl font-semibold text-gray-900 dark:text-[#e9e9e7]">文档库</h1>
    </header>
    <main class="mx-auto w-full max-w-3xl flex-1 overflow-y-auto p-6">
      <AppCard class="p-6">
        <h2 class="text-lg font-semibold text-gray-900 dark:text-[#e9e9e7]">上传文档</h2>
        <p class="mt-1 text-sm text-gray-600 dark:text-[#9b9a97]">支持 {{ ACCEPTED.join(' / ') }}，单文件 ≤ 10MB，可多选。相同内容会按用户去重。</p>
        <div class="mt-4 flex flex-wrap items-center gap-3">
          <label>
            <input ref="fileInput" type="file" multiple :accept="ACCEPTED.join(',')" class="hidden" @change="onFilesChange" />
            <span class="inline-block cursor-pointer rounded-md bg-gray-100 px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-100 transition-colors duration-150 ease-out dark:bg-[#2f2f2f] dark:text-[#9b9a97] dark:hover:bg-[#2f2f2f]">选择文件</span>
          </label>
          <AppButton :disabled="uploading || pending.length === 0" @click="upload">{{ uploading ? '上传中…' : `上传 ${pending.length || ''} 个文件` }}</AppButton>
        </div>
        <ul v-if="pending.length" class="mt-3 space-y-1 text-sm text-gray-600 dark:text-[#9b9a97]">
          <li v-for="f in pending" :key="f.name" class="font-mono text-xs">{{ f.name }}（{{ (f.size / 1024).toFixed(1) }} KB）</li>
        </ul>
      </AppCard>

      <AppCard class="mt-4 p-6">
        <h2 class="text-lg font-semibold text-gray-900 dark:text-[#e9e9e7]">文档列表</h2>
        <p v-if="rows.length === 0" class="mt-3 text-sm text-gray-400 dark:text-[#6f6e69]">还没有文档，先上传一份吧</p>
        <ul v-else class="mt-3 divide-y divide-gray-200 dark:divide-white/10">
          <li v-for="row in rows" :key="row.document_id || row.file_name" class="group flex flex-col gap-1 py-3">
            <div class="flex items-center justify-between gap-3">
              <span class="flex items-center gap-2 truncate text-sm text-[#37352f] dark:text-[#e9e9e7]">
                <span class="opacity-0 transition-opacity duration-150 group-hover:opacity-100" aria-hidden="true">⋮⋮</span>
                {{ row.file_name }}
              </span>
              <span class="shrink-0 text-xs" :class="statusClass(row.status)">{{ statusText(row.status) }}</span>
            </div>
            <span v-if="row.document_id" class="font-mono text-xs text-gray-400 dark:text-[#6f6e69]">{{ row.document_id }}</span>
            <span v-if="row.error" class="text-xs text-[#eb5757]">{{ row.error }}</span>
          </li>
        </ul>
      </AppCard>
    </main>
  </div>
</template>
