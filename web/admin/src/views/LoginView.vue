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
  localStorage.setItem('oauth_state', res.data.state)
  window.location.href = res.data.url
}

onMounted(async () => {
  const code = route.query.code as string
  const provider = route.query.provider as string
  const state = route.query.state as string
  const savedState = localStorage.getItem('oauth_state')
  if (code && provider) {
    if (savedState && savedState !== state) {
      ElMessage.error('state 校验失败')
      return
    }
    localStorage.removeItem('oauth_state')
    const res = await callback(provider, code, state)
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
