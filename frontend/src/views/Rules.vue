<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检规则</h2>
        <p class="section-desc">内置 20 条规则：节点水位/压力/调度，以及 Pod 状态、重启、OOM、镜像拉取等。</p>
      </div>
      <button class="btn btn-primary" type="button" @click="openCreate">新建规则</button>
    </div>

    <div class="filters surface">
      <el-input v-model="filters.name" clearable placeholder="名称" style="width: 160px" />
      <el-select v-model="filters.rule_type" clearable placeholder="规则类型" style="width: 220px">
        <el-option label="全部" value="" />
        <el-option v-for="t in ruleTypes" :key="t.value" :label="t.label" :value="t.value" />
      </el-select>
      <el-select v-model="filters.enabled" clearable placeholder="启用状态" style="width: 140px">
        <el-option label="全部" value="" />
        <el-option label="启用" value="true" />
        <el-option label="停用" value="false" />
      </el-select>
      <button class="btn btn-primary" type="button" @click="query">查询</button>
    </div>

    <div class="surface table-wrap">
      <el-table :data="rules" v-loading="loading" empty-text="暂无规则">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="rule_type" label="类型" />
        <el-table-column prop="threshold" label="阈值" width="100" />
        <el-table-column prop="scope" label="范围" width="100" />
        <el-table-column prop="namespace" label="命名空间" width="120" />
        <el-table-column prop="enabled" label="启用" width="100">
          <template #default="{ row }">
            <el-switch
              :model-value="row.enabled"
              @change="(val: boolean) => toggleEnabled(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="openEdit(row)">编辑</button>
            <button class="btn btn-ghost run" type="button" @click="remove(row.id)">删除</button>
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

    <el-dialog v-model="dialog" :title="editingId ? '编辑规则' : '新建规则'" width="520px">
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.rule_type" style="width: 100%">
            <el-option v-for="t in ruleTypes" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="阈值"><el-input-number v-model="form.threshold" :min="0" /></el-form-item>
        <el-form-item label="范围">
          <el-select v-model="form.scope" style="width: 100%">
            <el-option label="cluster" value="cluster" />
            <el-option label="namespace" value="namespace" />
          </el-select>
        </el-form-item>
        <el-form-item label="命名空间"><el-input v-model="form.namespace" placeholder="可选" /></el-form-item>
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
  createRule,
  deleteRule,
  fetchRules,
  patchRuleEnabled,
  updateRule,
} from '../api'

const ruleTypes = [
  { value: 'node_cpu', label: '节点 CPU 水位 (node_cpu)' },
  { value: 'node_memory', label: '节点内存水位 (node_memory)' },
  { value: 'pod_restart', label: 'Pod 重启次数 (pod_restart)' },
  { value: 'pod_not_running', label: 'Pod 非 Running (pod_not_running)' },
  { value: 'node_not_ready', label: '节点 NotReady (node_not_ready)' },
  { value: 'node_disk_pressure', label: '节点磁盘压力 (node_disk_pressure)' },
  { value: 'node_memory_pressure', label: '节点内存压力 (node_memory_pressure)' },
  { value: 'node_pid_pressure', label: '节点 PID 压力 (node_pid_pressure)' },
  { value: 'node_network_unavailable', label: '节点网络不可用 (node_network_unavailable)' },
  { value: 'node_unschedulable', label: '节点不可调度 (node_unschedulable)' },
  { value: 'pod_pending', label: 'Pod Pending (pod_pending)' },
  { value: 'pod_failed', label: 'Pod Failed (pod_failed)' },
  { value: 'pod_unknown', label: 'Pod Unknown (pod_unknown)' },
  { value: 'pod_oomkilled', label: 'Pod OOMKilled (pod_oomkilled)' },
  { value: 'pod_image_pull_backoff', label: '镜像拉取失败 (pod_image_pull_backoff)' },
  { value: 'pod_crash_loop', label: 'CrashLoopBackOff (pod_crash_loop)' },
  { value: 'pod_not_ready', label: 'Pod 未就绪 (pod_not_ready)' },
  { value: 'pod_evicted', label: 'Pod 被驱逐 (pod_evicted)' },
  { value: 'container_not_ready', label: '容器未就绪 (container_not_ready)' },
  { value: 'pod_restart_high', label: 'Pod 高频重启 (pod_restart_high)' },
]

const rules = ref<any[]>([])
const loading = ref(false)
const dialog = ref(false)
const editingId = ref<number | null>(null)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = ref({ name: '', rule_type: '', enabled: '' })
const form = ref({
  name: '',
  rule_type: 'node_cpu',
  threshold: 80,
  scope: 'cluster',
  namespace: '',
})

async function load() {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page: page.value,
      page_size: pageSize.value,
      name: filters.value.name || undefined,
      rule_type: filters.value.rule_type || undefined,
    }
    if (filters.value.enabled === 'true') params.enabled = true
    if (filters.value.enabled === 'false') params.enabled = false
    const data = await fetchRules(params)
    rules.value = data.items || []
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
  form.value = {
    name: '',
    rule_type: 'cpu_high',
    threshold: 80,
    scope: 'cluster',
    namespace: '',
  }
  dialog.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  form.value = {
    name: row.name,
    rule_type: row.rule_type,
    threshold: row.threshold,
    scope: row.scope || 'cluster',
    namespace: row.namespace || '',
  }
  dialog.value = true
}

async function submit() {
  try {
    if (editingId.value) {
      await updateRule(editingId.value, form.value)
      ElMessage.success('规则已更新')
    } else {
      await createRule(form.value)
      ElMessage.success('规则已创建')
    }
    dialog.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '操作失败')
  }
}

async function toggleEnabled(row: any, enabled: boolean) {
  const prev = row.enabled
  row.enabled = enabled
  try {
    await patchRuleEnabled(row.id, enabled)
    ElMessage.success(enabled ? '已启用' : '已停用')
  } catch (e: any) {
    row.enabled = prev
    ElMessage.error(e?.response?.data?.message || e?.message || '更新失败')
  }
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该规则？', '删除确认')
    await deleteRule(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '删除失败')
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
.run {
  min-height: 32px;
  padding: 0 10px;
  font-size: 12px;
  margin-right: 4px;
}
</style>
