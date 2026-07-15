<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">告警中心</h2>
        <p class="section-desc">巡检命中异常规则后生成的告警记录；支持多选批量清理。</p>
      </div>
      <button
        class="btn btn-primary"
        type="button"
        :disabled="!selectedIds.length"
        @click="batchRemove"
      >
        批量清理{{ selectedIds.length ? `（${selectedIds.length}）` : '' }}
      </button>
    </div>

    <div class="filters surface">
      <el-select v-model="filters.status" clearable placeholder="状态" style="width: 150px">
        <el-option label="全部" value="" />
        <el-option label="open" value="open" />
        <el-option label="acknowledged" value="acknowledged" />
        <el-option label="closed" value="closed" />
      </el-select>
      <el-select v-model="filters.level" clearable placeholder="级别" style="width: 140px">
        <el-option label="全部" value="" />
        <el-option label="critical" value="critical" />
        <el-option label="warning" value="warning" />
        <el-option label="info" value="info" />
      </el-select>
      <el-input v-model="filters.rule_type" clearable placeholder="规则类型" style="width: 160px" />
      <button class="btn btn-primary" type="button" @click="query">查询</button>
    </div>

    <div class="surface table-wrap">
      <el-table
        :data="items"
        v-loading="loading"
        empty-text="暂无告警"
        row-key="id"
        @selection-change="onSelectionChange"
      >
        <el-table-column type="selection" width="48" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="level" label="级别" width="120">
          <template #default="{ row }">
            <span class="level" :class="row.level">{{ row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="rule_type" label="规则" />
        <el-table-column prop="content" label="内容" />
        <el-table-column prop="status" label="状态" width="120" />
        <el-table-column label="采集时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.collected_at || row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="320">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="setStatus(row.id, 'open')">open</button>
            <button class="btn btn-ghost run" type="button" @click="setStatus(row.id, 'acknowledged')">确认</button>
            <button class="btn btn-ghost run" type="button" @click="setStatus(row.id, 'closed')">关闭</button>
            <button class="btn btn-ghost run" type="button" @click="remove(row.id)">删除</button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pager">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100, 500, 1000]"
          layout="total, sizes, prev, pager, next"
          @current-change="load"
          @size-change="onSizeChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { batchDeleteAlerts, deleteAlert, fetchAlerts, patchAlertStatus } from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = ref({ status: '', level: '', rule_type: '' })
const selectedIds = ref<number[]>([])

function formatTime(v: string) {
  if (!v) return '-'
  try {
    const d = new Date(v)
    if (Number.isNaN(d.getTime()) || d.getFullYear() < 2000) return '-'
    return d.toLocaleString()
  } catch {
    return v
  }
}

async function load() {
  loading.value = true
  selectedIds.value = []
  try {
    const data = await fetchAlerts({
      page: page.value,
      page_size: pageSize.value,
      status: filters.value.status || undefined,
      level: filters.value.level || undefined,
      rule_type: filters.value.rule_type || undefined,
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

function onSelectionChange(rows: any[]) {
  selectedIds.value = (rows || []).map((r) => r.id)
}

async function setStatus(id: number, status: string) {
  try {
    await patchAlertStatus(id, status)
    ElMessage.success('状态已更新')
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '更新失败')
  }
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该告警？', '删除确认')
    await deleteAlert(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '删除失败')
  }
}

async function batchRemove() {
  if (!selectedIds.value.length) return
  try {
    await ElMessageBox.confirm(
      `确认清理选中的 ${selectedIds.value.length} 条告警？此操作不可恢复。`,
      '批量清理',
    )
    const res: any = await batchDeleteAlerts(selectedIds.value)
    ElMessage.success(`已清理 ${res?.deleted ?? selectedIds.value.length} 条`)
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '批量清理失败')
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
.btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.level {
  font-family: var(--font-display);
  font-size: 12px;
  text-transform: uppercase;
  padding: 4px 8px;
  border-radius: 999px;
  background: rgba(245, 158, 11, 0.15);
  color: #fbbf24;
}
.level.critical {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}
.level.info,
.level.tip {
  background: rgba(56, 189, 248, 0.15);
  color: #38bdf8;
}
</style>
