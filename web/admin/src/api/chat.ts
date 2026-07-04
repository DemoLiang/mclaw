import client from './client'

export interface Conversation {
  id: number
  conversationId: string
  agentId: number
  title: string
}

export interface Message {
  id: number
  role: string
  content: string
}

export function listConversations() {
  return client.get('/conversations')
}

export function createConversation(agentId: number) {
  return client.post('/conversations', { agentId })
}

export function listMessages(conversationId: string) {
  return client.get(`/conversations/${conversationId}/messages`)
}

export function sendMessage(conversationId: string, message: string) {
  return fetch('/api/chat/completions', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${localStorage.getItem('access_token')}`,
    },
    body: JSON.stringify({ conversationId, message }),
  })
}
