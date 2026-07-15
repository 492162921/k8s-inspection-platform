<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检任务</h2>
        <p class="section-desc">
          状态为 active 且 Cron 合法时由服务端自动调度；也可立即执行。重叠执行会跳过本轮。
        </p>
      </div>
      <button class="btn btn-primary" type="button" @click="openCreate">创建任务</button>
    </div>

    <div class="filters surface">
      <el-input v-model="filters.name" clearable placeholder="名称" style="width: 160px" />
      <el-select v-model="filters.cluster_id" clearable placeholder="集群" style="width: 180px">
        <el-option label="全部" :value="0" />
        <el-option
          v-for="c in clusterOptions"
          :key="c.id"
          :label="c.name"
          :value="c.id"
        />
      </el-select>
      <el-select v-model="filters.status" clearable placeholder="状态" style="width: 140px">
        <el-option label="全部" value="" />
        <el-option label="active" value="active" />
        <el-option label="paused" value="paused" />
      </el-select>
      <button class="btn btn-primary" type="button" @click="query">查询</button>
    </div>

    <div class="surface table-wrap">
      <el-table :data="items" v-loading="loading" empty-text="暂无任务">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" />
        <el-table-column label="集群" width="140">
          <template #default="{ row }">
            {{ row.cluster?.name || row.cluster_id }}
          </template>
        </el-table-column>
        <el-table-column prop="cron_expr" label="Cron" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="最近执行" min-width="180">
          <template #default="{ row }">
            <span v-if="row.last_inspection">
              #{{ row.last_inspection.id }} · {{ row.last_inspection.status }} · 异常{{ row.last_inspection.anomaly_count }}
              <br />
              <small>{{ formatTime(row.last_inspection.started_at) }}</small>
            </span>
            <span v-else class="muted">尚未执行</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="openEdit(row)">编辑</button>
            <button class="btn btn-ghost run" type="button" @click="remove(row.id)">删除</button>
            <button class="btn btn-ghost run" type="button" @click="run(row.id)">执行</button>
            <button class="btn btn-ghost run" type="button" @click="openInspections(row)">记录</button>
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

    <el-dialog v-model="dialog" :title="editingId ? '编辑任务' : '创建任务'" width="520px">
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="集群">
          <el-select v-model="form.cluster_id" style="width: 100%" placeholder="选择集群">
            <el-option
              v-for="c in clusterOptions"
              :key="c.id"
              :label="c.name"
              :value="c.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="规则">
          <el-select
            v-model="form.rule_ids"
            multiple
            style="width: 100%"
            placeholder="选择规则"
          >
            <el-option
              v-for="r in ruleOptions"
              :key="r.id"
              :label="`${r.name} (${r.rule_type})`"
              :value="r.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="Cron"><el-input v-model="form.cron_expr" placeholder="*/5 * * * *" /></el-form-item>
        <el-form-item v-if="editingId" label="状态">
          <el-select v-model="form.status" style="width: 100%">
            <el-option label="active" value="active" />
            <el-option label="paused" value="paused" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="dialog = false">取消</button>
        <button class="btn btn-primary" type="button" @click="submit">确定</button>
      </template>
    </el-dialog>

    <el-dialog v-model="inspDialog" :title="`巡检记录 · ${inspTaskName}`" width="640px">
      <el-table :data="inspItems" v-loading="inspLoading" empty-text="暂无巡检记录" max-height="360">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="anomaly_count" label="异常数" width="90" />
        <el-table-column label="开始时间">
          <template #default="{ row }">{{ formatTime(row.started_at) }}</template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createTask,
  deleteTask,
  fetchClusters,
  fetchRules,
  fetchTaskInspections,
  fetchTasks,
  getTask,
  runTask,
  updateTask,
} from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const dialog = ref(false)
const editingId = ref<number | null>(null)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const clusterOptions = ref<any[]>([])
const ruleOptions = ref<any[]>([])
const filters = ref({ name: '', cluster_id: 0 as number, status: '' })
const form = ref({
  name: '',
  cluster_id: undefined as number | undefined,
  rule_ids: [] as number[],
  cron_expr: '*/5 * * * *',
  status: 'active',
})
const inspDialog = ref(false)
const inspLoading = ref(false)
const inspItems = ref<any[]>([])
const inspTaskName = ref('')

function formatTime(v: string) {
  if (!v) return '-'
  try {
    return new Date(v).toLocaleString()
  } catch {
    return v
  }
}

async function loadPickers() {
  const [clusters, rules] = await Promise.all([
    fetchClusters({ page: 1, page_size: 100 }),
    fetchRules({ page: 1, page_size: 100 }),
  ])
  clusterOptions.value = clusters.items || []
  ruleOptions.value = rules.items || []
}

async function load() {
  loading.value = true
  try {
    const data = await fetchTasks({
      page: page.value,
      page_size: pageSize.value,
      name: filters.value.name || undefined,
      cluster_id: filters.value.cluster_id || undefined,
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
  form.value = {
    name: '',
    cluster_id: clusterOptions.value[0]?.id,
    rule_ids: [],
    cron_expr: '*/5 * * * *',
    status: 'active',
  }
  dialog.value = true
}

async function openEdit(row: any) {
  editingId.value = row.id
  try {
    const task: any = await getTask(row.id)
    form.value = {
      name: task.name,
      cluster_id: task.cluster_id,
      rule_ids: (task.rules || []).map((r: any) => r.id),
      cron_expr: task.cron_expr || '',
      status: task.status || 'active',
    }
    dialog.value = true
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '加载任务失败')
  }
}

async function submit() {
  if (!form.value.cluster_id) {
    ElMessage.warning('请选择集群')
    return
  }
  if (!form.value.rule_ids.length) {
    ElMessage.warning('请选择至少一个规则')
    return
  }
  try {
    const payload = {
      name: form.value.name,
      cluster_id: form.value.cluster_id,
      rule_ids: form.value.rule_ids,
      cron_expr: form.value.cron_expr,
    }
    if (editingId.value) {
      await updateTask(editingId.value, { ...payload, status: form.value.status })
      ElMessage.success('任务已更新')
    } else {
      await createTask(payload)
      ElMessage.success('任务已创建')
    }
    dialog.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '操作失败')
  }
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该任务？', '删除确认')
    await deleteTask(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '删除失败')
  }
}

async function run(id: number) {
  try {
    const res: any = await runTask(id)
    ElMessage.success(`巡检完成，异常 ${res.anomaly_count} 项`)
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '执行失败')
  }
}

async function openInspections(row: any) {
  inspTaskName.value = row.name || `#${row.id}`
  inspDialog.value = true
  inspLoading.value = true
  try {
    const data = await fetchTaskInspections(row.id, { page: 1, page_size: 20 })
    inspItems.value = data.items || []
  } catch (e: any) {
    inspItems.value = []
    ElMessage.error(e?.response?.data?.message || e?.message || '加载巡检记录失败')
  } finally {
    inspLoading.value = false
  }
}

onMounted(async () => {
  await loadPickers()
  await load()
})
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
.muted {
  opacity: 0.55;
  font-size: 12px;
}
small {
  opacity: 0.7;
  font-size: 11px;
}
</style>
