import client from './client'

export interface Agent {
  id: number
  name: string
  description: string
  systemPrompt: string
  modelName: string
  workspaceId?: number
  primaryKbId?: number
}

export function listAgents() {
  return client.get('/agents')
}

export function createAgent(data: Partial<Agent>) {
  return client.post('/agents', data)
}

export function updateAgent(id: number, data: Partial<Agent>) {
  return client.put(`/agents/${id}`, data)
}

export function deleteAgent(id: number) {
  return client.delete(`/agents/${id}`)
}

export function bindKBs(id: number, kbIds: number[]) {
  return client.post(`/agents/${id}/bind-kbs`, { kbIds })
}
