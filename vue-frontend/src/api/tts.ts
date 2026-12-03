import { http, unwrapResponse } from './http'
import type { TTSQueryResponse, TTSCreateResponse } from '@/types/api'

export function createTTSTask(text: string) {
  return http.post<TTSCreateResponse>('/AI/chat/tts', { text }).then((r) => unwrapResponse(r.data))
}

export function queryTTSTask(taskId: string) {
  return http.get<TTSQueryResponse>('/AI/chat/tts/query', { params: { task_id: taskId } }).then((r) => unwrapResponse(r.data))
}
