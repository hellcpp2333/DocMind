import { http, unwrapResponse } from './http'
import type { DocumentListResponse, DocumentStatusResponse, UploadResponse } from '@/types/api'

// uploadDocuments 以重复 file 字段发送多个文件，字段名由后端控制器约定。
export function uploadDocuments(files: File[]) {
  const form = new FormData()
  for (const file of files) form.append('file', file)
  return http
    .post<UploadResponse>('/file/upload', form, { headers: { 'Content-Type': 'multipart/form-data' } })
    .then((r) => unwrapResponse(r.data))
}

export function queryDocument(documentId: string) {
  return http
    .get<DocumentStatusResponse>('/file/query', { params: { document_id: documentId } })
    .then((r) => unwrapResponse(r.data))
}

// listDocuments 拉取当前用户全部文档，limit 默认 100。
export function listDocuments(limit = 100) {
  return http.get<DocumentListResponse>('/file/list', { params: { limit } }).then((r) => unwrapResponse(r.data))
}