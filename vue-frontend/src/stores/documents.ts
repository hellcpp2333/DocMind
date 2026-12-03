import { defineStore } from 'pinia'
import { ref } from 'vue'
import { listDocuments } from '@/api/document'
import type { DocumentInfo } from '@/types/api'

// 已索引文档缓存：聊天页选择 document_ids 的数据源，由文档库写入与 loadAll 拉取。
export const useDocumentsStore = defineStore('documents', () => {
  const indexed = ref<DocumentInfo[]>([])

  function upsert(doc: DocumentInfo) {
    if (doc.status !== 'indexed' || !doc.document_id) return
    const existing = indexed.value.find((d) => d.document_id === doc.document_id)
    if (existing) Object.assign(existing, doc)
    else indexed.value.push(doc)
  }

  function remove(documentId: string) {
    indexed.value = indexed.value.filter((d) => d.document_id !== documentId)
  }


  // loadAll 从数据库拉取用户全部文档并缓存 indexed 项；幂等，供聊天页挂载时调用。
  async function loadAll() {
    try {
      const res = await listDocuments()
      for (const doc of res.documents ?? []) upsert(doc)
    } catch {
      // 列表加载失败不打断聊天页；选择器仍可用手动输入兜底。
    }
  }

  return { indexed, upsert, remove, loadAll }
})
