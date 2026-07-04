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
