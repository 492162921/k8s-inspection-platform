<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">集群管理</h2>
        <p class="section-desc">上传 kubeconfig 接入集群（演示可用 stub）。</p>
      </div>
      <button class="btn btn-primary" type="button" @click="openCreate">接入集群</button>
    </div>

    <div class="filters surface">
      <el-input v-model="filters.name" clearable placeholder="名称" style="width: 180px" />
      <el-select v-model="filters.status" clearable placeholder="状态" style="width: 160px">
        <el-option label="全部" value="" />
        <el-option label="connected" value="connected" />
        <el-option label="disconnected" value="disconnected" />
      </el-select>
      <button class="btn btn-primary" type="button" @click="query">查询</button>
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
        <el-table-column label="操作" width="260">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="openEdit(row)">编辑</button>
            <button class="btn btn-ghost run" type="button" @click="remove(row.id)">删除</button>
            <button class="btn btn-ghost run" type="button" @click="doRefresh(row.id)">刷新</button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, prev, pager, next, sizes"
          @current-change="load"
          @size-change="onSizeChange"
        />
      </div>
    </div>

    <el-dialog v-model="dialog" :title="editingId ? '编辑集群' : '接入集群'" width="520px">
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="kubeconfig">
          <el-input
            v-model="form.kubeconfig"
            type="textarea"
            :rows="6"
            :placeholder="editingId ? '留空则不更换 kubeconfig' : '粘贴 kubeconfig 内容'"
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
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createCluster,
  deleteCluster,
  fetchClusters,
  refreshCluster,
  updateCluster,
} from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const dialog = ref(false)
const editingId = ref<number | null>(null)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = ref({ name: '', status: '' })
const form = ref({ name: '', kubeconfig: '' })

async function load() {
  loading.value = true
  try {
    const data = await fetchClusters({
      page: page.value,
      page_size: pageSize.value,
      name: filters.value.name || undefined,
      status: filters.value.status || undefined,
    })
    items.value = data.items || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

function query() {
  page.value = 1
  load()
}

function onSizeChange() {
  page.value = 1
  load()
}

function openCreate() {
  editingId.value = null
  form.value = { name: '', kubeconfig: 'apiVersion: v1\nkind: Config\n' }
  dialog.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  form.value = { name: row.name, kubeconfig: '' }
  dialog.value = true
}

async function submit() {
  try {
    if (editingId.value) {
      const payload: { name: string; kubeconfig?: string } = { name: form.value.name }
      if (form.value.kubeconfig.trim()) {
        payload.kubeconfig = form.value.kubeconfig
      } else {
        payload.kubeconfig = ''
      }
      const cluster: any = await updateCluster(editingId.value, payload)
      if (cluster?.status === 'disconnected') {
        ElMessage.warning('已更新，但集群状态为 disconnected，请检查 kubeconfig')
      } else {
        ElMessage.success('集群已更新')
      }
    } else {
      await createCluster(form.value)
      ElMessage.success('集群已接入')
    }
    dialog.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '操作失败')
  }
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该集群？', '删除确认')
    await deleteCluster(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '删除失败')
  }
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
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  padding: 12px 14px;
  margin-bottom: 14px;
}
.table-wrap {
  padding: 8px 12px 12px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  padding: 12px 4px 4px;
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
  margin-right: 4px;
}
</style>
