// 后端统一响应包装；status_code 为 1000 时表示成功。
export interface ApiResponse<T = undefined> {
  status_code: number
  status_msg: string
  data?: T
}

export interface LoginResponse extends ApiResponse {
  token?: string
}

export interface RegisterResponse extends ApiResponse {
  token?: string
}

// 与后端 model.SessionInfo 的 json tag 逐字一致：sessionId / name。
export interface SessionItem {
  sessionId: string
  name: string
}

export interface SessionsResponse extends ApiResponse {
  sessions?: SessionItem[]
}

// 与后端 model.History 的 json tag 逐字一致：is_user / content。
export interface HistoryItem {
  is_user: boolean
  content: string
}

export interface HistoryResponse extends ApiResponse {
  history?: HistoryItem[]
}

export interface ChatRequest {
  question: string
  modelType: string
  sessionId?: string
  document_ids?: string[]
}

export interface NewSessionChatResponse extends ApiResponse {
  Information?: string
  sessionId?: string
}

export interface ChatResponse extends ApiResponse {
  Information?: string
}

export interface DocumentInfo {
  document_id: string
  file_name: string
  document_url: string
  status: 'processing' | 'indexed' | 'failed' | string
  error?: string
}

export interface UploadResponse extends ApiResponse {
  documents?: DocumentInfo[]
}

export interface DocumentStatusResponse extends ApiResponse {
  document?: DocumentInfo
}

export interface TTSCreateResponse extends ApiResponse {
  task_id?: string
}

export interface TTSQueryResponse extends ApiResponse {
  task_status?: string
  task_result?: string
}

export interface ImageRecognizeResponse extends ApiResponse {
  class_name?: string
}

// 业务错误：携带后端状态码，便于页面按码分流。
export class ApiError extends Error {
  readonly statusCode: number
  constructor(statusCode: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.statusCode = statusCode
  }
}

export interface DocumentListResponse extends ApiResponse {
  documents?: DocumentInfo[]
}