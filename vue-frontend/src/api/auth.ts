import { http, unwrapResponse } from './http'
import type { LoginResponse, RegisterResponse, ApiResponse } from '@/types/api'

export function login(username: string, password: string) {
  return http.post<LoginResponse>('/user/login', { username, password }).then((r) => unwrapResponse(r.data))
}

export function requestCaptcha(email: string) {
  return http.post<ApiResponse>('/user/captcha', { email }).then((r) => unwrapResponse(r.data))
}

export function register(email: string, captcha: string, password: string) {
  return http.post<RegisterResponse>('/user/register', { email, captcha, password }).then((r) => unwrapResponse(r.data))
}
