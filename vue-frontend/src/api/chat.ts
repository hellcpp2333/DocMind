import { http, unwrapResponse } from './http'
import type { ChatRequest, ChatResponse, HistoryResponse, NewSessionChatResponse, SessionsResponse } from '@/types/api'

export function listSessions() {
  return http.get<SessionsResponse>('/AI/chat/sessions').then((r) => unwrapResponse(r.data))
}

export function getHistory(sessionId: string) {
  return http.get<HistoryResponse>('/AI/chat/history', { params: { sessionId } }).then((r) => unwrapResponse(r.data))
}

export function sendToNewSession(body: ChatRequest) {
  return http.post<NewSessionChatResponse>('/AI/chat/send-new-session', body).then((r) => unwrapResponse(r.data))
}

export function sendToSession(body: ChatRequest) {
  return http.post<ChatResponse>('/AI/chat/send', body).then((r) => unwrapResponse(r.data))
}

export interface StreamHandlers {
  onSessionId: (sessionId: string) => void
  onChunk: (chunk: string) => void
  onError: (message: string) => void
  signal?: AbortSignal
}

// streamChat 用 fetch 读取 SSE，按空行分帧解析 data: 行，遇到 [DONE] 结束。
// expectsSessionId 仅新会话路径为 true：首个数据帧是 sessionId 绑定帧，需与 JSON 正文区分。
export async function streamChat(
  path: '/AI/chat/send-stream' | '/AI/chat/send-stream-new-session',
  body: ChatRequest,
  handlers: StreamHandlers,
  expectsSessionId = false,
): Promise<void> {
  const token = localStorage.getItem('token')
  const response = await fetch(`/api${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: JSON.stringify(body),
    signal: handlers.signal,
  })
  if (!response.ok || !response.body) {
    throw new Error(`HTTP ${response.status}`)
  }
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let gotContent = false
  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buffer += decoder.decode(value, { stream: true })
    const frames = buffer.split('\n\n')
    buffer = frames.pop() ?? ''
    for (const frame of frames) {
      // 同帧多行 data: 按 SSE 标准用换行拼接为完整 payload。
      const dataLines: string[] = []
      for (const line of frame.split('\n')) {
        if (!line.startsWith('data:')) continue
        dataLines.push(line.slice(5).replace(/^ /, ''))
      }
      if (dataLines.length === 0) continue
      const payload = dataLines.join('\n')
      if (!payload) continue
      if (payload === '[DONE]') return
      if (isErrorFrame(payload)) {
        handlers.onError(parseErrorFrame(payload))
        return
      }
      if (expectsSessionId && !gotContent) {
        const parsed = tryParseSessionFrame(payload)
        if (parsed) {
          handlers.onSessionId(parsed)
          continue
        }
      }
      gotContent = true
      handlers.onChunk(payload)
    }
  }
}

// tryParseSessionFrame 识别流式首帧 {"sessionId":"..."}。
function tryParseSessionFrame(payload: string): string | null {
  if (!payload.startsWith('{')) return null
  try {
    const obj: unknown = JSON.parse(payload)
    if (obj && typeof obj === 'object' && 'sessionId' in obj && typeof obj.sessionId === 'string') {
      return obj.sessionId
    }
  } catch {
    return null
  }
  return null
}

// isErrorFrame 识别统一错误帧 {"error": "..."}。
function isErrorFrame(payload: string): boolean {
  if (!payload.startsWith('{"error"')) return false
  try {
    const obj: unknown = JSON.parse(payload)
    return typeof obj === 'object' && obj !== null && 'error' in obj
  } catch {
    return false
  }
}

// parseErrorFrame 提取错误消息，解析失败时返回原始内容。
function parseErrorFrame(payload: string): string {
  try {
    const obj: unknown = JSON.parse(payload)
    if (typeof obj === 'object' && obj !== null && 'error' in obj && typeof obj.error === 'string') {
      return obj.error
    }
  } catch {
    // 保持原始内容返回
  }
  return payload
}
