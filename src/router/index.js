import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login.vue'
import Chat from '@/pages/Chat.vue'

const routes = [
  { path: '/', redirect: '/auth' },
  { path: '/auth', component: Login },
  { path: '/chat', component: Chat, component: () => import('../pages/Chat.vue') },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

export default router
