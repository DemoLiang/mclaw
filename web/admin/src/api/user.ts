import client from './client'

export interface Workspace {
  id: number
  name: string
  type: string
  slug: string
}

export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: string
}

export function listWorkspaces() {
  return client.get('/workspaces')
}

export function createWorkspace(data: Partial<Workspace>) {
  return client.post('/workspaces', data)
}

export function addMember(workspaceId: number, userId: number, role: string) {
  return client.post(`/workspaces/${workspaceId}/members`, { userId, role })
}

export function listUsers() {
  return client.get('/users')
}
