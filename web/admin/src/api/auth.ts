import client from './client'

export interface LoginResult {
  user: {
    id: number
    username: string
    nickname: string
    avatar: string
    role: string
  }
  accessToken: string
  refreshToken: string
}

export function getLoginURL(provider: string) {
  return client.get('/auth/login', { params: { provider } })
}

export function callback(provider: string, code: string, state?: string) {
  return client.get('/auth/callback', { params: { provider, code, state } })
}

export function getMe() {
  return client.get('/auth/me')
}
