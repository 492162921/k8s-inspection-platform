<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">集群管理</h2>
        <p class="section-desc">上传 kubeconfig 接入集群（演示可用 stub）。</p>
      </div>
      <button class="btn btn-primary" type="button" @click="dialog = true">接入集群</button>
    </div>

    <div class="surface table-wrap">
      <el-table :data="items" v-loading="loading" empty-text="暂无集群，请先接入">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="status" label="状态">
          <template #default="{ row }">
            <span class="status-chip" :class="row.status">
              <i class="status-dot" :class="row.status === 'connected' ? '' : 'warn'" />
              {{ row.status }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="k8s_version" label="K8s 版本" />
        <el-table-column prop="node_count" label="节点数" width="100" />
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="doRefresh(row.id)">刷新真实数据</button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialog" title="接入集群" width="520px">
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="kubeconfig">
          <el-input
            v-model="form.kubeconfig"
            type="textarea"
            :rows="6"
            placeholder="粘贴 kubeconfig 内容"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="dialog = false">取消</button>
        <button class="btn btn-primary" type="button" @click="submit">确定</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { createCluster, fetchClusters, refreshCluster } from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const dialog = ref(false)
const form = ref({ name: '', kubeconfig: 'apiVersion: v1\nkind: Config\n' })

async function load() {
  loading.value = true
  try {
    const data: any = await fetchClusters()
    items.value = data.items || []
  } finally {
    loading.value = false
  }
}

async function submit() {
  await createCluster(form.value)
  ElMessage.success('集群已接入')
  dialog.value = false
  load()
}

async function doRefresh(id: number) {
  try {
    await refreshCluster(id)
    ElMessage.success('已用真实 kubeconfig 刷新')
    load()
  } catch (e: any) {
    ElMessage.error(e?.message || '刷新失败：请检查 kubeconfig 与网络连通性')
    load()
  }
}

onMounted(load)
</script>

<style scoped>
.table-wrap {
  padding: 8px 12px 12px;
}
.status-chip {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  font-family: var(--font-display);
  font-size: 12px;
}
.run {
  min-height: 32px;
  padding: 0 10px;
  font-size: 12px;
}
</style>
