<template>
  <div class="login-page">
    <div class="backdrop" aria-hidden="true" />
    <div class="panel surface">
      <div class="brand-block">
        <span class="mark" />
        <div>
          <h1>曜石巡检</h1>
          <p>KubePulse Console</p>
        </div>
      </div>
      <p class="hint">使用管理员账号登录控制台。演示账号 admin / admin123</p>
      <el-form @submit.prevent="onSubmit" label-position="top">
        <el-form-item label="用户名">
          <el-input v-model="username" size="large" autocomplete="username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input
            v-model="password"
            type="password"
            size="large"
            show-password
            autocomplete="current-password"
          />
        </el-form-item>
        <button class="btn btn-primary submit" type="submit" :disabled="loading">
          {{ loading ? '登录中…' : '登录控制台' }}
        </button>
      </el-form>
      <router-link class="back" to="/">← 返回落地页</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../store/auth'

const username = ref('admin')
const password = ref('admin123')
const loading = ref(false)
const router = useRouter()
const auth = useAuthStore()

async function onSubmit() {
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    router.push('/app/dashboard')
  } catch (e: any) {
    ElMessage.error(e?.message || '登录失败，请确认后端已启动')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  position: relative;
}

.backdrop {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(ellipse 50% 40% at 20% 20%, rgba(34, 197, 94, 0.12), transparent 55%),
    linear-gradient(160deg, #020617, #0b1220 60%, #020617);
}

.panel {
  position: relative;
  width: min(420px, 100%);
  padding: 32px 28px;
}

.brand-block {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 18px;
}

.brand-block h1 {
  margin: 0;
  font-size: 22px;
}

.brand-block p {
  margin: 2px 0 0;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.mark {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: linear-gradient(145deg, #22c55e, #0f172a);
  border: 1px solid rgba(34, 197, 94, 0.45);
}

.hint {
  margin: 0 0 20px;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.submit {
  width: 100%;
  margin-top: 4px;
}

.back {
  display: inline-block;
  margin-top: 18px;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.back:hover {
  color: var(--color-accent);
}
</style>
