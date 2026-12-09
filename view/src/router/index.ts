import { createRouter, createWebHistory } from 'vue-router'
import { loadAuth } from '@/ws'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/Login.vue'),
      meta: { public: true },
    },
    {
      path: '/',
      component: () => import('@/layout/Layout.vue'),
      redirect: '/dashboard',
      children: [
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('@/views/Dashboard.vue'),
          meta: { title: '首页' },
        },
        {
          path: 'cdc',
          name: 'cdc',
          component: () => import('@/views/CDC.vue'),
          meta: { title: 'CDC 管理' },
        },
        {
          path: 'sink',
          name: 'sink',
          component: () => import('@/views/Sink.vue'),
          meta: { title: 'SINK 管理' },
        },
        {
          path: 'task',
          name: 'task',
          component: () => import('@/views/Task.vue'),
          meta: { title: 'TASK 管理' },
        },
        {
          path: 'lua',
          name: 'lua',
          component: () => import('@/views/Lua.vue'),
          meta: { title: 'LUA 管理' },
        },
        {
          path: 'engine/:name',
          name: 'engine',
          component: () => import('@/views/Engine.vue'),
          meta: { title: '数据管理' },
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('@/views/Users.vue'),
          meta: { title: '用户管理', admin: true },
        },
      ],
    },
  ],
})

router.beforeEach((to) => {
  const auth = loadAuth()
  if (!to.meta.public && !auth) return '/login'
  if (to.path === '/login' && auth) return '/dashboard'
  if (to.meta.admin && auth?.role !== 'admin') return '/dashboard'
  return true
})

export default router
