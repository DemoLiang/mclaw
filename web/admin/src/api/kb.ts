import client from './client'

export interface KB {
  id: number
  name: string
  description: string
  ownerType: string
  ownerId: number
  workspaceId: number
}

export interface Document {
  id: number
  kbId: number
  filename: string
  status: string
  createdAt: string
}

export interface KBACL {
  subjectType: string
  subjectId: string
  permission: string
}

export function listKBs() {
  return client.get('/kbs')
}

export function createKB(data: Partial<KB>) {
  return client.post('/kbs', data)
}

export function deleteKB(id: number) {
  return client.delete(`/kbs/${id}`)
}

export function listDocuments(id: number) {
  return client.get(`/kbs/${id}/documents`)
}

export function uploadDocument(id: number, file: File) {
  const form = new FormData()
  form.append('file', file)
  return client.post(`/kbs/${id}/documents`, form)
}

export function setACL(id: number, acls: KBACL[]) {
  return client.post(`/kbs/${id}/acls`, { acls })
}

export function searchKB(id: number, query: string, topK = 5) {
  return client.post(`/kbs/${id}/search`, { query, topK })
}
