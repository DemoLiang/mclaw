# mclaw Frontend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal：** 用 Vue3 + TypeScript + Element Plus 实现最小可用的管理台，覆盖登录、Workspace、知识库、Agent、对话界面。

**Architecture：** 纯前端 SPA，通过 REST + SSE 调用后端；Pinia 管理用户状态；Vue Router 做页面路由；Axios 处理请求和 JWT 刷新。

**Tech Stack：** Vue 3, TypeScript, Vite, Element Plus, Pinia, Vue Router, Axios

**前置依赖：** 后端 API 已提供（foundation / kb / agent / chat）

---

## File Structure

```
web/admin/
├── index.html
├── package.json
├── vite.config.ts
├── tsconfig.json
├── src/
│   ├── main.ts
│   ├── App.vue
│   ├── router/
│   │   └── index.ts
│   ├── stores/
│   │   └── user.ts
│   ├── api/
│   │   ├── auth.ts
│   │   ├── user.ts
│   │   ├── kb.ts
│   │   ├── agent.ts
│   │   └── chat.ts
│   ├── views/
│   │   ├── LoginView.vue
│   │   ├── WorkspaceView.vue
│   │   ├── KBView.vue
│   │   ├── KBDetailView.vue
│   │   ├── AgentView.vue
│   │   └── ChatView.vue
│   └── components/
│       ├── ChatMessage.vue
│       └── KBUpload.vue
```

---

## Task 1: Project Scaffolding

**Files:**
- Create: `web/admin/package.json`
- Create: `web/admin/vite.config.ts`
- Create: `web/admin/tsconfig.json`
- Create: `web/admin/index.html`
- Create: `web/admin/src/main.ts`
- Create: `web/admin/src/App.vue`

- [ ] **Step 1: Create package.json**

```json
{
  "name": "mclaw-admin",
  "private": true,
  "version": "0.0.1",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vue-tsc --noEmit && vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.4.0",
    "vue-router": "^4.3.0",
    "pinia": "^2.1.0",
    "element-plus": "^2.7.0",
    "axios": "^1.7.0",
    "@element-plus/icons-vue": "^2.3.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.0.0",
    "typescript": "^5.4.0",
    "vite": "^5.2.0",
    "vue-tsc": "^2.0.0"
  }
}
```

- [ ] **Step 2: Create Vite config**

```ts
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, '')
      }
    }
  }
})
```

- [ ] **Step 3: Create tsconfig.json**

```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "module": "ESNext",
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "preserve",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"]
    }
  },
  "include": ["src/**/*.ts", "src/**/*.tsx", "src/**/*.vue"]
}
```

- [ ] **Step 4: Create index.html**

```html
<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>mclaw admin</title>
  </head>
  <body>
    <div id="app"></div>
    <script type="module" src="/src/main.ts"></script>
  </body>
</html>
```

- [ ] **Step 5: Create main.ts**

```ts
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(ElementPlus)
app.mount('#app')
```

- [ ] **Step 6: Create App.vue**

```vue
<template>
  <router-view />
</template>
```

- [ ] **Step 7: Install dependencies**

```bash
cd web/admin
npm install
```

- [ ] **Step 8: Commit**

```bash
git add web/admin
git commit -m "chore(web): scaffold vue3 admin project"
```

---

## Task 2: API Client and Store

**Files:**
- Create: `web/admin/src/api/client.ts`
- Create: `web/admin/src/stores/user.ts`
- Create: `web/admin/src/api/auth.ts`

- [ ] **Step 1: Create axios client**

```ts
import axios from 'axios'

const client = axios.create({
  baseURL: '/api',
  timeout: 30000,
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (res) => res,
  async (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('access_token')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  }
)

export default client
```

- [ ] **Step 2: Create user store**

```ts
import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface User {
  id: number
  username: string
  nickname: string
  avatar: string
  role: string
}

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  const token = ref(localStorage.getItem('access_token') || '')

  function setUser(u: User) {
    user.value = u
  }

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('access_token', t)
  }

  function logout() {
    user.value = null
    token.value = ''
    localStorage.removeItem('access_token')
  }

  return { user, token, setUser, setToken, logout }
})
```

- [ ] **Step 3: Create auth API**

```ts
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

export function callback(provider: string, code: string) {
  return client.get('/auth/callback', { params: { provider, code } })
}

export function getMe() {
  return client.get('/auth/me')
}
```

- [ ] **Step 4: Commit**

```bash
git add web/admin/src/api web/admin/src/stores
git commit -m "feat(web): add axios client, user store and auth api"
```

---

## Task 3: Router and Login

**Files:**
- Create: `web/admin/src/router/index.ts`
- Create: `web/admin/src/views/LoginView.vue`

- [ ] **Step 1: Create router**

```ts
import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '../views/LoginView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginView },
    { path: '/', redirect: '/chat' },
    { path: '/chat', component: () => import('../views/ChatView.vue') },
    { path: '/agents', component: () => import('../views/AgentView.vue') },
    { path: '/kbs', component: () => import('../views/KBView.vue') },
    { path: '/workspaces', component: () => import('../views/WorkspaceView.vue') },
  ],
})

router.beforeEach((to) => {
  const token = localStorage.getItem('access_token')
  if (!token && to.path !== '/login') {
    return '/login'
  }
})

export default router
```

- [ ] **Step 2: Create LoginView**

```vue
<template>
  <div class="login-page">
    <el-button type="primary" size="large" @click="loginWithWeCom">
      企业微信登录
    </el-button>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { callback, getLoginURL } from '../api/auth'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

async function loginWithWeCom() {
  const res = await getLoginURL('wecom')
  window.location.href = res.data.url
}

onMounted(async () => {
  const code = route.query.code as string
  const provider = route.query.provider as string
  if (code && provider) {
    const res = await callback(provider, code)
    const data = res.data as { user: any; accessToken: string }
    userStore.setToken(data.accessToken)
    userStore.setUser(data.user)
    ElMessage.success('登录成功')
    router.push('/chat')
  }
})
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
```

- [ ] **Step 3: Commit**

```bash
git add web/admin/src/router web/admin/src/views/LoginView.vue
git commit -m "feat(web): add router and login view"
```

---

## Task 4: Agent Management View

**Files:**
- Create: `web/admin/src/api/agent.ts`
- Create: `web/admin/src/views/AgentView.vue`

- [ ] **Step 1: Create agent API**

```ts
import client from './client'

export interface Agent {
  id: number
  name: string
  description: string
  systemPrompt: string
  modelName: string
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
```

- [ ] **Step 2: Create AgentView**

```vue
<template>
  <div class="p-4">
    <h2>数字员工</h2>
    <el-button type="primary" @click="dialogVisible = true">新建 Agent</el-button>

    <el-table :data="agents" class="mt-4">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="modelName" label="模型" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button size="small" @click="editAgent(row)">编辑</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" title="Agent">
      <el-form :model="form">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="模型">
          <el-input v-model="form.modelName" />
        </el-form-item>
        <el-form-item label="系统提示词">
          <el-input v-model="form.systemPrompt" type="textarea" rows="6" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listAgents, createAgent, updateAgent, type Agent } from '../api/agent'

const agents = ref<Agent[]>([])
const dialogVisible = ref(false)
const form = reactive<Partial<Agent>>({
  name: '',
  modelName: 'deepseek-chat',
  systemPrompt: 'You are a helpful assistant.',
})
let editingId: number | null = null

async function load() {
  const res = await listAgents()
  agents.value = res.data as Agent[]
}

function editAgent(row: Agent) {
  editingId = row.id
  form.name = row.name
  form.modelName = row.modelName
  form.systemPrompt = row.systemPrompt
  dialogVisible.value = true
}

async function save() {
  try {
    if (editingId) {
      await updateAgent(editingId, form)
    } else {
      await createAgent({ ...form, workspaceId: 1 })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  }
}

onMounted(load)
</script>
```

- [ ] **Step 3: Commit**

```bash
git add web/admin/src/api/agent.ts web/admin/src/views/AgentView.vue
git commit -m "feat(web): add agent management view"
```

---

## Task 5: Knowledge Base View

**Files:**
- Create: `web/admin/src/api/kb.ts`
- Create: `web/admin/src/views/KBView.vue`
- Create: `web/admin/src/components/KBUpload.vue`

- [ ] **Step 1: Create KB API**

```ts
import client from './client'

export interface KB {
  id: number
  name: string
  description: string
  ownerType: string
  ownerId: number
  workspaceId: number
}

export function listKBs() {
  return client.get('/kbs')
}

export function createKB(data: Partial<KB>) {
  return client.post('/kbs', data)
}

export function uploadDocument(id: number, file: File) {
  const form = new FormData()
  form.append('file', file)
  return client.post(`/kbs/${id}/documents`, form)
}
```

- [ ] **Step 2: Create KBView**

```vue
<template>
  <div class="p-4">
    <h2>知识库</h2>
    <el-button type="primary" @click="dialogVisible = true">新建知识库</el-button>

    <el-table :data="kbs" class="mt-4">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="ownerType" label="类型" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <KBUpload :kb-id="row.id" @success="load" />
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" title="知识库">
      <el-form :model="form">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listKBs, createKB, type KB } from '../api/kb'
import KBUpload from '../components/KBUpload.vue'

const kbs = ref<KB[]>([])
const dialogVisible = ref(false)
const form = reactive<Partial<KB>>({ name: '', description: '' })

async function load() {
  const res = await listKBs()
  kbs.value = res.data as KB[]
}

async function save() {
  await createKB({ ...form, ownerType: 'user', workspaceId: 1 })
  ElMessage.success('创建成功')
  dialogVisible.value = false
  await load()
}

onMounted(load)
</script>
```

- [ ] **Step 3: Create KBUpload component**

```vue
<template>
  <el-upload :auto-upload="false" :on-change="handleChange" :show-file-list="false">
    <el-button size="small">上传文档</el-button>
  </el-upload>
</template>

<script setup lang="ts">
import { ElMessage } from 'element-plus'
import { uploadDocument } from '../api/kb'

const props = defineProps<{ kbId: number }>()
const emit = defineEmits(['success'])

async function handleChange(file: any) {
  try {
    await uploadDocument(props.kbId, file.raw)
    ElMessage.success('上传成功，处理中')
    emit('success')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '上传失败')
  }
}
</script>
```

- [ ] **Step 4: Commit**

```bash
git add web/admin/src/api/kb.ts web/admin/src/views/KBView.vue web/admin/src/components/KBUpload.vue
git commit -m "feat(web): add knowledge base view and upload"
```

---

## Task 6: Chat View

**Files:**
- Create: `web/admin/src/api/chat.ts`
- Create: `web/admin/src/views/ChatView.vue`
- Create: `web/admin/src/components/ChatMessage.vue`

- [ ] **Step 1: Create chat API**

```ts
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
```

- [ ] **Step 2: Create ChatMessage component**

```vue
<template>
  <div :class="['message', role]">
    <div class="bubble">{{ content }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ role: string; content: string }>()
</script>

<style scoped>
.message { margin: 8px 0; display: flex; }
.message.user { justify-content: flex-end; }
.bubble { padding: 10px 14px; border-radius: 8px; background: #f0f0f0; max-width: 70%; }
.message.user .bubble { background: #409eff; color: white; }
</style>
```

- [ ] **Step 3: Create ChatView**

```vue
<template>
  <div class="chat-layout">
    <aside class="sidebar">
      <el-button type="primary" @click="startNewChat">新对话</el-button>
      <el-menu :default-active="activeConversation">
        <el-menu-item
          v-for="conv in conversations"
          :key="conv.conversationId"
          :index="conv.conversationId"
          @click="selectConversation(conv)"
        >
          {{ conv.title || '未命名' }}
        </el-menu-item>
      </el-menu>
    </aside>

    <main class="chat-main">
      <div class="messages">
        <ChatMessage
          v-for="msg in messages"
          :key="msg.id"
          :role="msg.role"
          :content="msg.content"
        />
        <ChatMessage v-if="streaming" role="assistant" :content="streamContent" />
      </div>

      <div class="input-area">
        <el-input
          v-model="input"
          type="textarea"
          :rows="2"
          placeholder="输入消息..."
          @keydown.enter.prevent="send"
        />
        <el-button type="primary" @click="send">发送</el-button>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listConversations, createConversation, listMessages, sendMessage, type Conversation, type Message } from '../api/chat'
import ChatMessage from '../components/ChatMessage.vue'

const conversations = ref<Conversation[]>([])
const activeConversation = ref('')
const messages = ref<Message[]>([])
const input = ref('')
const streaming = ref(false)
const streamContent = ref('')
const defaultAgentId = ref(1)

async function loadConversations() {
  const res = await listConversations()
  conversations.value = res.data as Conversation[]
}

async function selectConversation(conv: Conversation) {
  activeConversation.value = conv.conversationId
  const res = await listMessages(conv.conversationId)
  messages.value = res.data as Message[]
}

async function startNewChat() {
  if (!defaultAgentId.value) {
    ElMessage.warning('请先创建 Agent')
    return
  }
  const res = await createConversation(defaultAgentId.value)
  const conv = res.data as Conversation
  conversations.value.unshift(conv)
  await selectConversation(conv)
}

async function send() {
  if (!input.value.trim() || !activeConversation.value) return
  const text = input.value
  input.value = ''

  messages.value.push({ id: Date.now(), role: 'user', content: text })
  streaming.value = true
  streamContent.value = ''

  const res = await sendMessage(activeConversation.value, text)
  const reader = res.body?.getReader()
  if (!reader) return

  const decoder = new TextDecoder()
  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    const chunk = decoder.decode(value)
    const lines = chunk.split('\n')
    for (const line of lines) {
      if (line.startsWith('data: ')) {
        const data = line.slice(6)
        if (data === '[DONE]') continue
        streamContent.value += data
      }
    }
  }

  messages.value.push({ id: Date.now() + 1, role: 'assistant', content: streamContent.value })
  streaming.value = false
  streamContent.value = ''
}

onMounted(loadConversations)
</script>

<style scoped>
.chat-layout { display: flex; height: 100vh; }
.sidebar { width: 240px; border-right: 1px solid #eee; padding: 16px; }
.chat-main { flex: 1; display: flex; flex-direction: column; }
.messages { flex: 1; overflow-y: auto; padding: 16px; }
.input-area { padding: 16px; border-top: 1px solid #eee; display: flex; gap: 8px; }
</style>
```

- [ ] **Step 4: Commit**

```bash
git add web/admin/src/api/chat.ts web/admin/src/views/ChatView.vue web/admin/src/components/ChatMessage.vue
git commit -m "feat(web): add chat view with sse streaming"
```

---

## Task 7: Workspace View

**Files:**
- Create: `web/admin/src/api/user.ts`
- Create: `web/admin/src/views/WorkspaceView.vue`

- [ ] **Step 1: Create user API**

```ts
import client from './client'

export interface Workspace {
  id: number
  name: string
  type: string
}

export function listWorkspaces() {
  return client.get('/workspaces')
}

export function listUsers() {
  return client.get('/users')
}
```

- [ ] **Step 2: Create WorkspaceView**

```vue
<template>
  <div class="p-4">
    <h2>我的空间</h2>
    <el-table :data="workspaces">
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="type" label="类型" />
    </el-table>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listWorkspaces, type Workspace } from '../api/user'

const workspaces = ref<Workspace[]>([])

onMounted(async () => {
  const res = await listWorkspaces()
  workspaces.value = res.data as Workspace[]
})
</script>
```

- [ ] **Step 3: Commit**

```bash
git add web/admin/src/api/user.ts web/admin/src/views/WorkspaceView.vue
git commit -m "feat(web): add workspace view"
```

---

## Task 8: Build and Verify

- [ ] **Step 1: Build frontend**

```bash
cd web/admin
npm run build
```

Expected: `dist/` generated without TypeScript errors.

- [ ] **Step 2: Run dev server**

```bash
npm run dev
```

Open `http://localhost:5173`, verify login and navigation.

- [ ] **Step 3: Commit build artifacts check**

```bash
git commit --allow-empty -m "feat(frontend): complete frontend plan"
```

---

## Spec Coverage & Self-Review

- [ ] **Spec coverage:**
  - Web 管理台 → Task 1
  - 登录 → Task 3
  - Agent 管理 → Task 4
  - 知识库管理 → Task 5
  - 对话界面 → Task 6
  - Workspace 查看 → Task 7

- [ ] **Placeholder scan:**
  - No TODO/TBD in production code
  - `defaultAgentId` hardcoded to 1; acceptable for MVP

- [ ] **Type consistency:**
  - API response types match backend JSON tags

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-06-24-mclaw-frontend-plan.md`.

**Execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints

**Which approach?**
