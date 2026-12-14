<template>
  <div class="app-wrapper">
    <aside
      class="sidebar-container"
      :class="{ 'is-collapse': collapsed, 'is-resizing': resizing }"
      :style="{ width: sidebarWidthPx }"
    >
      <div class="logo-wrap">
        <el-icon :size="22"><Monitor /></el-icon>
        <span v-if="!collapsed" class="logo-text">{{ appTitle }}</span>
      </div>
      <el-menu
        :default-active="active"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409eff"
        :collapse="collapsed"
        router
      >
        <el-menu-item index="/dashboard">
          <el-icon><Odometer /></el-icon>
          <span>首页</span>
        </el-menu-item>

        <el-menu-item
          v-for="eng in engines.state.list"
          :key="eng.name"
          :index="`/engine/${eng.name}`"
        >
          <el-icon><Coin /></el-icon>
          <template #title>
            <span>{{ eng.name }} ({{ eng.type }})</span>
          </template>
        </el-menu-item>

        <el-menu-item index="/cdc">
          <el-icon><Connection /></el-icon>
          <span>CDC 管理</span>
        </el-menu-item>
        <el-menu-item index="/sink">
          <el-icon><Share /></el-icon>
          <span>SINK 管理</span>
        </el-menu-item>
        <el-menu-item index="/task">
          <el-icon><List /></el-icon>
          <span>TASK 管理</span>
        </el-menu-item>
        <el-menu-item index="/lua">
          <el-icon><Document /></el-icon>
          <span>LUA 管理</span>
        </el-menu-item>

        <el-menu-item v-if="auth?.role === 'admin'" index="/users">
          <el-icon><User /></el-icon>
          <span>用户管理</span>
        </el-menu-item>
      </el-menu>

      <div
        v-show="!collapsed"
        class="sidebar-resizer"
        title="拖动调节宽度"
        @mousedown.prevent="startResize"
      />
    </aside>

    <div class="main-container">
      <div class="navbar">
        <div class="navbar-left">
          <el-icon class="hamburger" @click="toggleCollapse">
            <Fold v-if="!collapsed" />
            <Expand v-else />
          </el-icon>
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="route.meta.title">{{ breadcrumb }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div>
          <el-dropdown>
            <span class="el-dropdown-link" style="cursor:pointer;display:flex;align-items:center;gap:6px">
              <el-icon><Avatar /></el-icon>
              {{ auth?.username }}
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
      <div class="app-main">
        <CachedRouterView />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ws, type AuthState } from '@/ws'
import { useEngines } from '@/stores/engines'
import { getAppTitle } from '@/utils/appTitle'
import CachedRouterView from './CachedRouterView.vue'

const appTitle = getAppTitle()

const SIDEBAR_KEY = 'dc_sidebar_width'
const COLLAPSE_WIDTH = 64
const MIN_WIDTH = 160
const MAX_WIDTH = 480
const DEFAULT_WIDTH = 210

const route = useRoute()
const router = useRouter()
const collapsed = ref(false)
const resizing = ref(false)
const sidebarWidth = ref(loadWidth())
const auth = ref<AuthState | null>(ws.getAuth())
const engines = useEngines()

const active = computed(() => {
  if (route.path.startsWith('/engine/')) {
    const name = String(route.params.name || '')
    return name ? `/engine/${name}` : route.path
  }
  return route.path
})
const breadcrumb = computed(() => {
  if (route.name === 'engine') {
    const eng = engines.state.list.find((e) => e.name === route.params.name)
    return eng ? `${eng.name} (${eng.type})` : String(route.params.name || '')
  }
  return String(route.meta.title || '')
})
const sidebarWidthPx = computed(() =>
  `${collapsed.value ? COLLAPSE_WIDTH : sidebarWidth.value}px`,
)

function loadWidth() {
  const n = Number(localStorage.getItem(SIDEBAR_KEY))
  if (Number.isFinite(n) && n >= MIN_WIDTH && n <= MAX_WIDTH) return n
  return DEFAULT_WIDTH
}

function saveWidth(w: number) {
  localStorage.setItem(SIDEBAR_KEY, String(w))
}

function toggleCollapse() {
  collapsed.value = !collapsed.value
}

function onMouseMove(e: MouseEvent) {
  if (!resizing.value) return
  const next = Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, e.clientX))
  sidebarWidth.value = next
}

function stopResize() {
  if (!resizing.value) return
  resizing.value = false
  saveWidth(sidebarWidth.value)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('mouseup', stopResize)
}

function startResize() {
  if (collapsed.value) return
  resizing.value = true
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
  window.addEventListener('mousemove', onMouseMove)
  window.addEventListener('mouseup', stopResize)
}

onMounted(async () => {
  ws.onAuthChange(() => {
    auth.value = ws.getAuth()
  })
  try {
    await engines.refresh()
  } catch (e: any) {
    if (String(e.message).includes('unauthorized')) {
      ws.setAuth(null)
      router.push('/login')
    }
  }
})

onBeforeUnmount(() => {
  stopResize()
})

async function logout() {
  try {
    await ws.request('logout')
  } catch {
    /* ignore */
  }
  ws.setAuth(null)
  router.push('/login')
}
</script>

<style scoped>
.el-menu {
  border-right: none;
}

.sidebar-container {
  position: relative;
}

.sidebar-container.is-resizing {
  transition: none;
}

.sidebar-resizer {
  position: absolute;
  top: 0;
  right: -3px;
  width: 6px;
  height: 100%;
  cursor: col-resize;
  z-index: 20;
}

.sidebar-resizer:hover,
.sidebar-container.is-resizing .sidebar-resizer {
  background: rgba(64, 158, 255, 0.45);
}
</style>
