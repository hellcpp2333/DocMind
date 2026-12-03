import { http, unwrapResponse } from './http'
import type { ImageRecognizeResponse } from '@/types/api'

export function recognizeImage(file: File) {
  const form = new FormData()
  form.append('image', file)
  return http
    .post<ImageRecognizeResponse>('/image/recognize', form, { headers: { 'Content-Type': 'multipart/form-data' } })
    .then((r) => unwrapResponse(r.data))
}
