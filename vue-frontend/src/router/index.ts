import { createRouter, createWebHistory } from 'vue-router'
import appConfig from '@/config/app.json'

const routes = [
  { path: '/', redirect: '/login' },
  { path: '/login', name: 'Login', component: () => import('@/views/LoginView.vue') },
  { path: '/register', name: 'Register', component: () => import('@/views/RegisterView.vue') },
  { path: '/menu', name: 'Menu', component: () => import('@/views/MenuView.vue'), meta: { requiresAuth: true } },
  { path: '/ai-chat', name: 'AIChat', component: () => import('@/views/AIChatView.vue'), meta: { requiresAuth: true } },
  { path: '/documents', name: 'Documents', component: () => import('@/views/DocumentsView.vue'), meta: { requiresAuth: true } },
  {
    path: '/image-recognition',
    name: 'ImageRecognition',
    component: () => import('@/views/ImageRecognitionView.vue'),
    meta: { requiresAuth: true },
  },
]

const router = createRouter({
  history: createWebHistory(appConfig.baseUrl),
  routes,
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  if (to.matched.some((record) => record.meta.requiresAuth) && !token) {
    next('/login')
  } else {
    next()
  }
})

export default router
