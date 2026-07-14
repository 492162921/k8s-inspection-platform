<template>
  <div class="shell">
    <aside class="sidebar">
      <div class="brand">
        <span class="mark" />
        <div>
          <strong>曜石巡检</strong>
          <small>Ops Console</small>
        </div>
      </div>
      <el-menu :default-active="route.path" router class="menu">
        <el-menu-item index="/app/dashboard">Dashboard</el-menu-item>
        <el-menu-item index="/app/clusters">集群管理</el-menu-item>
        <el-menu-item index="/app/rules">巡检规则</el-menu-item>
        <el-menu-item index="/app/tasks">巡检任务</el-menu-item>
        <el-menu-item index="/app/alerts">告警中心</el-menu-item>
        <el-menu-item index="/app/reports">巡检报告</el-menu-item>
      </el-menu>
      <div class="sidebar-foot">
        <span class="status-dot" />
        <span>只读巡检模式</span>
      </div>
    </aside>
    <div class="main">
      <header class="topbar">
        <div>
          <p class="eyebrow">Kubernetes Inspection</p>
          <h1>{{ title }}</h1>
        </div>
        <div class="actions">
          <router-link class="btn btn-ghost" to="/">落地页</router-link>
          <button class="btn btn-muted" type="button" @click="logout">退出</button>
        </div>
      </header>
      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../store/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const titles: Record<string, string> = {
  '/app/dashboard': '总览',
  '/app/clusters': '集群管理',
  '/app/rules': '巡检规则',
  '/app/tasks': '巡检任务',
  '/app/alerts': '告警中心',
  '/app/reports': '巡检报告',
}

const title = computed(() => titles[route.path] || '控制台')

function logout() {
  auth.logout()
  router.push('/login')
}
</script>

<style scoped>
.shell {
  min-height: 100vh;
  display: grid;
  grid-template-columns: var(--sidebar-w) 1fr;
  background: var(--color-background);
}

.sidebar {
  border-right: 1px solid var(--color-border-subtle);
  background: linear-gradient(180deg, #0b1220, #020617);
  padding: 20px 0;
  display: flex;
  flex-direction: column;
}

.brand {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 0 18px 20px;
}

.brand strong {
  display: block;
  font-family: var(--font-display);
  font-size: 15px;
}

.brand small {
  color: var(--color-text-secondary);
  font-size: 11px;
}

.mark {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: linear-gradient(145deg, #22c55e, #0f172a);
  border: 1px solid rgba(34, 197, 94, 0.45);
}

.menu {
  flex: 1;
}

.sidebar-foot {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 16px 20px;
  color: var(--color-text-secondary);
  font-size: 12px;
}

.main {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.topbar {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  padding: 20px 28px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: rgba(2, 6, 23, 0.7);
  backdrop-filter: blur(8px);
}

.eyebrow {
  margin: 0 0 4px;
  color: var(--color-text-tertiary);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.topbar h1 {
  margin: 0;
  font-size: 22px;
}

.actions {
  display: flex;
  gap: 10px;
}

.content {
  padding: 24px 28px 40px;
}

@media (max-width: 900px) {
  .shell {
    grid-template-columns: 1fr;
  }
  .sidebar {
    border-right: none;
    border-bottom: 1px solid var(--color-border-subtle);
  }
  .content,
  .topbar {
    padding-left: 16px;
    padding-right: 16px;
  }
}
</style>
