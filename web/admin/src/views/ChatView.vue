<template>
  <div class="chat-layout">
    <aside class="sidebar">
      <div class="mb-2">
        <el-select v-model="selectedAgentId" placeholder="选择 Agent" class="w-full">
          <el-option v-for="a in agents" :key="a.id" :label="a.name" :value="a.id" />
        </el-select>
      </div>
      <el-button type="primary" @click="startNewChat" class="mb-2">新对话</el-button>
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
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { listConversations, createConversation, listMessages, sendMessage, type Conversation, type Message } from '../api/chat'
import { listAgents, type Agent } from '../api/agent'
import ChatMessage from '../components/ChatMessage.vue'

const agents = ref<Agent[]>([])
const selectedAgentId = ref<number | undefined>(undefined)
const conversations = ref<Conversation[]>([])
const activeConversation = ref('')
const messages = ref<Message[]>([])
const input = ref('')
const streaming = ref(false)
const streamContent = ref('')

async function loadAgents() {
  const res = await listAgents()
  agents.value = res.data as Agent[]
  if (agents.value.length && !selectedAgentId.value) {
    selectedAgentId.value = agents.value[0].id
  }
}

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
  if (!selectedAgentId.value) {
    ElMessage.warning('请先选择 Agent')
    return
  }
  const res = await createConversation(selectedAgentId.value)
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

onMounted(() => {
  loadAgents()
  loadConversations()
})
</script>

<style scoped>
.chat-layout { display: flex; height: 100vh; }
.sidebar { width: 240px; border-right: 1px solid #eee; padding: 16px; }
.chat-main { flex: 1; display: flex; flex-direction: column; }
.messages { flex: 1; overflow-y: auto; padding: 16px; }
.input-area { padding: 16px; border-top: 1px solid #eee; display: flex; gap: 8px; }
.w-full { width: 100%; }
.mb-2 { margin-bottom: 8px; }
.ml-2 { margin-left: 8px; }
</style>
