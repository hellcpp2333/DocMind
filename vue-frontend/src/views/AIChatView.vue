<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppSidebar from '@/components/ui/AppSidebar.vue'
import { getHistory, listSessions, sendToNewSession, sendToSession, streamChat } from '@/api/chat'
import { createTTSTask, queryTTSTask } from '@/api/tts'
import { ApiError } from '@/types/api'
import { useToast } from '@/composables/useToast'
import { useDocumentsStore } from '@/stores/documents'
import { renderMarkdown } from '@/utils/markdown'

const router = useRouter()
const toast = useToast()
const documentsStore = useDocumentsStore()

interface SessionRow {
  id: string
  title: string
}

interface ChatMessage {
  id: number
  role: 'user' | 'assistant'
  content: string
  streaming?: boolean
}

const MODEL_OPTIONS = [
  { value: '1', label: '阿里百炼' },
  { value: '2', label: '阿里百炼 RAG' },
  { value: '3', label: '阿里百炼 MCP' },
]

const sessions = ref<SessionRow[]>([])
const currentSessionId = ref<string | null>(null)
const messages = ref<ChatMessage[]>([])
const inputMessage = ref('')
const loading = ref(false)
const selectedModel = ref('2')
const isStreaming = ref(true)
const selectedDocumentIds = ref<string[]>([])
const manualDocumentId = ref('')
const messagesRef = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLTextAreaElement | null>(null)
const ttsLoadingId = ref<number | null>(null)
let messageSeq = 0
let abortController: AbortController | null = null

const canSend = computed(() => inputMessage.value.trim() !== '' && !loading.value)
const scopeLabel = computed(() => (selectedDocumentIds.value.length === 0 ? '全部文档' : `已选 ${selectedDocumentIds.value.length} 篇`))

async function loadSessions() {
  try {
    const res = await listSessions()
    // 数据库按 created_at desc 返回，顺序稳定；标题为建会话时的首个问题。
    sessions.value = (res.sessions ?? []).map((s) => ({ id: String(s.sessionId), title: s.name || `会话 ${s.sessionId}` }))
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '加载会话失败')
  }
}

function newChat() {
  currentSessionId.value = null
  messages.value = []
}

function selectSession(id: string) {
  currentSessionId.value = id
  messages.value = []
  void syncHistory(id)
}

async function syncHistory(id: string = currentSessionId.value ?? '') {
  if (!id) return
  try {
    const res = await getHistory(id)
    messages.value = (res.history ?? []).map((h) => ({ id: ++messageSeq, role: h.is_user ? 'user' : 'assistant', content: h.content }))
    await scrollToBottom()
  } catch (err) {
    // 4001：内存与数据库均无该会话消息时的兜底提示。
    if (err instanceof ApiError && err.statusCode === 4001) toast.push('该会话历史暂不可用，重新提问即可继续对话')
    else toast.error(err instanceof ApiError ? err.message : '同步历史失败')
  }
}

// 切换模型即新建会话：后端按 sessionId 缓存助手并忽略后续 modelType。
function onModelChange() {
  newChat()
}

function toggleDocument(id: string) {
  selectedDocumentIds.value = selectedDocumentIds.value.includes(id)
    ? selectedDocumentIds.value.filter((x) => x !== id)
    : [...selectedDocumentIds.value, id]
}

function addManualDocument() {
  const id = manualDocumentId.value.trim()
  if (!id) return
  documentsStore.upsert({ document_id: id, file_name: id, document_url: '', status: 'indexed' })
  if (!selectedDocumentIds.value.includes(id)) selectedDocumentIds.value.push(id)
  manualDocumentId.value = ''
}

// requestBody 使用发送时刻捕获的问题文本，不从已清空的输入框读取。
function requestBody(question: string) {
  return {
    question,
    modelType: selectedModel.value,
    ...(currentSessionId.value ? { sessionId: currentSessionId.value } : {}),
    ...(selectedDocumentIds.value.length ? { document_ids: [...selectedDocumentIds.value] } : {}),
  }
}

async function scrollToBottom() {
  await nextTick()
  messagesRef.value?.scrollTo({ top: messagesRef.value.scrollHeight })
}

async function send() {
  if (!canSend.value) return
  const question = inputMessage.value.trim()
  inputMessage.value = ''
  messages.value.push({ id: ++messageSeq, role: 'user', content: question })
  loading.value = true
  const path = currentSessionId.value ? '/AI/chat/send-stream' : '/AI/chat/send-stream-new-session'
  const body = requestBody(question)
  try {
    if (isStreaming.value) {
      const assistant: ChatMessage = { id: ++messageSeq, role: 'assistant', content: '', streaming: true }
      messages.value.push(assistant)
      abortController = new AbortController()
      await streamChat(
        path,
        body,
        {
          signal: abortController.signal,
          onSessionId: (sid) => {
            currentSessionId.value = sid
            if (!sessions.value.some((s) => s.id === sid)) sessions.value.unshift({ id: sid, title: question })
          },
          onChunk: (chunk) => {
            assistant.content += chunk
            void scrollToBottom()
          },
          onError: (message) => {
            assistant.streaming = false
            toast.error(message)
          },
        },
        path === '/AI/chat/send-stream-new-session',
      )
      assistant.streaming = false
    } else {
      const res = currentSessionId.value ? await sendToSession(body) : await sendToNewSession(body)
      if (!currentSessionId.value && res.sessionId) {
        currentSessionId.value = res.sessionId
        if (!sessions.value.some((s) => s.id === res.sessionId)) sessions.value.unshift({ id: res.sessionId, title: question })
      }
      messages.value.push({ id: ++messageSeq, role: 'assistant', content: res.Information ?? '' })
    }
    await scrollToBottom()
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') toast.push('已停止生成')
    else toast.error(err instanceof ApiError ? err.message : '发送失败')
    const last = messages.value[messages.value.length - 1]
    if (last?.role === 'assistant') last.streaming = false
  } finally {
    loading.value = false
    abortController = null
    inputRef.value?.focus()
  }
}

function abort() {
  abortController?.abort()
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    void send()
  }
}

// playTTS：创建任务 → 等待 5 秒 → 每 2 秒轮询，最多 30 次。
async function playTTS(message: ChatMessage) {
  if (!message.content.trim() || ttsLoadingId.value !== null) return
  ttsLoadingId.value = message.id
  try {
    const created = await createTTSTask(message.content)
    if (!created.task_id) throw new ApiError(6001, '无法创建语音任务')
    // 首次 1s 后轮询，之后每 2s 一次，上限 45 次（约 90s），覆盖长文本合成。
    await new Promise((resolve) => window.setTimeout(resolve, 1000))
    for (let attempt = 0; attempt < 45; attempt++) {
      const res = await queryTTSTask(created.task_id)
      if (res.task_status === 'Success' && res.task_result) {
        new Audio(res.task_result).play().catch(() => toast.error('音频播放失败'))
        return
      }
      if (res.task_status !== 'Running' && res.task_status !== 'Created') {
        toast.error('语音合成失败')
        return
      }
      await new Promise((resolve) => window.setTimeout(resolve, 2000))
    }
    toast.error('语音合成超时')
  } catch (err) {
    toast.error(err instanceof ApiError ? err.message : '语音接口请求失败')
  } finally {
    ttsLoadingId.value = null
  }
}

onMounted(() => {
  void loadSessions()
  void documentsStore.loadAll()
  inputRef.value?.focus()
})

onBeforeUnmount(() => abortController?.abort())
</script>

<template>
  <div class="flex h-full">
    <AppSidebar>
      <div class="flex items-center justify-between border-b border-gray-200 px-4 py-3 dark:border-white/10">
        <span class="text-sm text-gray-600 dark:text-[#9b9a97]">会话</span>
        <AppButton variant="ghost" @click="newChat">＋ 新聊天</AppButton>
      </div>
      <ul class="flex-1 overflow-y-auto py-1">
        <li v-for="s in sessions" :key="s.id">
          <button
            type="button"
            class="group flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-gray-600 hover:bg-[#efedea] active:bg-[#e3e1db] transition-colors duration-150 ease-out dark:text-[#9b9a97] dark:hover:bg-[#2f2f2f] dark:active:bg-[#353535]"
            :class="{ 'bg-[#efedea] dark:bg-[#2f2f2f]': currentSessionId === s.id }"
            @click="selectSession(s.id)"
          >
            <span class="shrink-0 opacity-0 transition-opacity duration-150 group-hover:opacity-100" aria-hidden="true">⋮⋮</span>
            <span class="truncate">{{ s.title }}</span>
          </button>
        </li>
      </ul>
      <div class="border-t border-gray-200 p-3 dark:border-white/10">
        <AppButton variant="ghost" class="w-full" @click="router.push('/menu')">← 返回菜单</AppButton>
      </div>
    </AppSidebar>

    <section class="flex min-w-0 flex-1 flex-col">
      <header class="nv-panel flex flex-wrap items-center gap-3 px-4 py-2">
        <label class="flex items-center gap-1 text-xs text-gray-600 dark:text-[#9b9a97]">
          模型
          <select v-model="selectedModel" class="rounded-md border border-gray-200 bg-white px-2 py-1 text-xs text-gray-900 transition-colors duration-150 ease-out focus:border-[#2383e2] focus:outline-none dark:border-white/10 dark:bg-[#202020] dark:text-[#e9e9e7] dark:focus:border-[#4da3d4]" @change="onModelChange">
            <option v-for="opt in MODEL_OPTIONS" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
          </select>
        </label>
        <label class="flex items-center gap-1 text-xs text-gray-600 dark:text-[#9b9a97]">
          <input v-model="isStreaming" type="checkbox" class="accent-[#2eaadc]" />
          流式
        </label>
        <span class="text-xs text-gray-400 dark:text-[#6f6e69]">范围：{{ scopeLabel }}</span>
        <AppButton variant="ghost" :disabled="!currentSessionId" @click="syncHistory()">同步历史</AppButton>
      </header>

      <AppCard class="mx-4 mt-3 rounded-md p-3">
        <div class="flex flex-wrap items-center gap-2 text-xs text-gray-600 dark:text-[#9b9a97]">
          <span>文档范围</span>
          <label v-for="doc in documentsStore.indexed" :key="doc.document_id" class="flex items-center gap-1">
            <input type="checkbox" class="accent-[#2eaadc]" :checked="selectedDocumentIds.includes(doc.document_id)" @change="toggleDocument(doc.document_id)" />
            <span class="max-w-[12rem] truncate">{{ doc.file_name }}</span>
          </label>
          <input v-model="manualDocumentId" placeholder="手动输入 document_id" class="w-56 border-0 border-b-2 border-b-transparent border-transparent rounded-none bg-transparent px-1 py-1 text-xs text-gray-900 placeholder-gray-400 transition-all duration-150 ease-out focus:border-b-[#2383e2] focus:border-b-2 focus:outline-none dark:border-b-transparent dark:text-[#e9e9e7] dark:placeholder-[#6f6e69] dark:focus:border-b-[#4da3d4]" @keydown.enter.prevent="addManualDocument" />
          <AppButton variant="ghost" @click="addManualDocument">添加</AppButton>
        </div>
      </AppCard>

      <div ref="messagesRef" class="flex-1 space-y-3 overflow-y-auto p-4">
        <p v-if="messages.length === 0" class="text-sm text-gray-400 dark:text-[#6f6e69]">输入问题开始对话。默认使用 RAG 模型检索你的文档。</p>
        <div v-for="m in messages" :key="m.id" class="flex" :class="m.role === 'user' ? 'justify-end' : 'justify-start'">
          <div class="max-w-[80%] rounded-md px-3 py-2 text-sm transition-colors duration-150 ease-out" :class="m.role === 'user' ? 'bg-blue-50 text-[#37352f] dark:bg-[#253036] dark:text-[#e9e9e7]' : 'bg-transparent text-[#37352f] dark:text-[#e9e9e7]'">
            <!-- 用户消息保持纯文本，不渲染用户输入的 Markdown。 -->
            <p v-if="m.role === 'user'" class="whitespace-pre-wrap break-words">{{ m.content }}</p>
            <div v-else>
              <div class="md-body" v-html="renderMarkdown(m.content)"></div>
              <span v-if="m.streaming" class="text-[#2eaadc]">▍</span>
            </div>
            <div v-if="m.role === 'assistant' && !m.streaming && m.content" class="mt-1">
              <button type="button" class="text-xs text-[#2eaadc] transition-colors duration-150 ease-out hover:text-[#2383e2] hover:underline disabled:opacity-40" :disabled="ttsLoadingId !== null" @click="playTTS(m)">{{ ttsLoadingId === m.id ? '合成中…' : '朗读' }}</button>
            </div>
          </div>
        </div>
      </div>

      <div class="nv-panel flex items-end gap-2 p-3">
        <textarea v-model="inputMessage" rows="2" placeholder="请输入问题，Enter 发送，Shift+Enter 换行" class="flex-1 resize-none border-0 border-b-2 border-b-transparent border-transparent rounded-none bg-transparent px-1 py-1.5 text-sm text-gray-900 placeholder-gray-400 transition-all duration-150 ease-out focus:border-b-[#2383e2] focus:border-b-2 focus:outline-none dark:border-b-transparent dark:text-[#e9e9e7] dark:placeholder-[#6f6e69] dark:focus:border-b-[#4da3d4]" @keydown="onKeydown" />
        <AppButton v-if="!loading" :disabled="!canSend" @click="send">发送</AppButton>
        <AppButton v-else variant="secondary" @click="abort">停止</AppButton>
      </div>
    </section>
  </div>
</template>

<style scoped>
/* v-html 注入的节点不带 scoped 标记，必须用 :deep 穿透；颜色走主题变量以适配明暗。 */
.md-body {
  line-height: 1.7;
  word-break: break-word;
}
.md-body :deep(h1),
.md-body :deep(h2),
.md-body :deep(h3),
.md-body :deep(h4) {
  font-weight: 600;
  color: var(--ns-text);
  margin: 1em 0 0.4em;
}
.md-body :deep(h1) { font-size: 1.3em; }
.md-body :deep(h2) { font-size: 1.2em; }
.md-body :deep(h3) { font-size: 1.1em; }
.md-body :deep(h4) { font-size: 1em; }
.md-body :deep(p) { margin: 0.4em 0; }
.md-body :deep(ul),
.md-body :deep(ol) { margin: 0.4em 0; padding-left: 1.5em; }
.md-body :deep(ul) { list-style: disc; }
.md-body :deep(ol) { list-style: decimal; }
.md-body :deep(li) { margin: 0.2em 0; }
.md-body :deep(code) {
  font-family: 'SF Mono', Menlo, Consolas, monospace;
  font-size: 0.9em;
  background: var(--ns-bg-hover);
  border-radius: 3px;
  padding: 0.1em 0.35em;
}
.md-body :deep(pre) {
  background: var(--ns-bg-hover);
  border-radius: 4px;
  padding: 0.75em;
  overflow-x: auto;
  margin: 0.6em 0;
}
.md-body :deep(pre code) {
  background: transparent;
  padding: 0;
  font-size: 0.85em;
}
.md-body :deep(blockquote) {
  margin: 0.6em 0;
  padding-left: 0.8em;
  border-left: 3px solid var(--ns-border);
  color: var(--ns-text-secondary);
}
.md-body :deep(a) {
  color: var(--ns-accent);
  text-decoration: none;
}
.md-body :deep(a:hover) { text-decoration: underline; }
.md-body :deep(table) {
  border-collapse: collapse;
  margin: 0.6em 0;
  width: 100%;
}
.md-body :deep(th),
.md-body :deep(td) {
  border: 1px solid var(--ns-border);
  padding: 0.35em 0.6em;
  text-align: left;
}
.md-body :deep(th) { font-weight: 600; }
.md-body :deep(hr) {
  border: none;
  border-top: 1px solid var(--ns-border);
  margin: 0.8em 0;
}
</style>