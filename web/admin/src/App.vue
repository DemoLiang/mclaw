<template>
  <div v-if="isAuthenticated" class="app-layout">
    <aside class="nav">
      <div class="logo">mclaw</div>
      <el-menu :default-active="activePath" router>
        <el-menu-item index="/chat">
          <span>对话</span>
        </el-menu-item>
        <el-menu-item index="/agents">
          <span>数字员工</span>
        </el-menu-item>
        <el-menu-item index="/kbs">
          <span>知识库</span>
        </el-menu-item>
        <el-menu-item index="/workspaces">
          <span>空间</span>
        </el-menu-item>
      </el-menu>
      <div class="logout">
        <span class="nickname">{{ userStore.user?.nickname }}</span>
        <el-button size="small" @click="logout">退出</el-button>
      </div>
    </aside>
    <main class="main">
      <router-view />
    </main>
  </div>
  <router-view v-else />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from './stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const isAuthenticated = computed(() => !!userStore.token)
const activePath = computed(() => route.path)

function logout() {
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.app-layout { display: flex; height: 100vh; }
.nav { width: 200px; border-right: 1px solid #eee; display: flex; flex-direction: column; }
.logo { padding: 16px; font-weight: bold; font-size: 20px; }
.logout { margin-top: auto; padding: 16px; display: flex; align-items: center; justify-content: space-between; }
.nickname { font-size: 14px; color: #666; }
.main { flex: 1; overflow: hidden; }
</style>
