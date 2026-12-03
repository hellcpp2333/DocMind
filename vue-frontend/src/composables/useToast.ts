import { ref } from 'vue'

export interface ToastItem {
  id: number
  message: string
  kind: 'info' | 'error' | 'success'
}

const items = ref<ToastItem[]>([])
let seq = 0

// 全局 toast：模块级状态，任何组件可直接调用，由 ToastHost 渲染。
export function useToast() {
  function push(message: string, kind: ToastItem['kind'] = 'info', ttl = 3000) {
    const id = ++seq
    items.value.push({ id, message, kind })
    window.setTimeout(() => dismiss(id), ttl)
  }
  function dismiss(id: number) {
    items.value = items.value.filter((t) => t.id !== id)
  }
  return { items, push, dismiss, error: (m: string) => push(m, 'error'), success: (m: string) => push(m, 'success') }
}
