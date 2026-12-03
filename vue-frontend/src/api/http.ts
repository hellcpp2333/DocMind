import axios, { AxiosError } from 'axios'
import { ApiError, type ApiResponse } from '@/types/api'

// 与参考前端一致：baseURL /api，开发期由 Vite 代理到后端 /api/v1。
export const http = axios.create({
  baseURL: '/api',
  timeout: 0,
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error: AxiosError<ApiResponse>) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      if (!window.location.pathname.endsWith('/login')) {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error)
  },
)

// unwrapResponse 把后端 { status_code, status_msg, ... } 归一为 data 或抛 ApiError。
export function unwrapResponse<T extends ApiResponse>(response: T): Omit<T, 'status_code' | 'status_msg'> {
  if (response.status_code !== 1000) {
    throw new ApiError(response.status_code, response.status_msg)
  }
  const { status_code: _code, status_msg: _msg, ...rest } = response
  return rest
}
