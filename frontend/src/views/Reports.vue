<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检报告</h2>
        <p class="section-desc">巡检结束后生成完整报告，并另存 ≤200 字钉钉摘要；推送仅发摘要，完整内容在平台查看。</p>
      </div>
      <button class="btn btn-primary" type="button" @click="genDialog = true">生成报告</button>
    </div>

    <div class="filters surface">
      <el-input v-model="filters.title" clearable placeholder="标题" style="width: 180px" />
      <el-input-number v-model="filters.inspection_id" :min="0" placeholder="巡检 ID" controls-position="right" />
      <button class="btn btn-primary" type="button" @click="query">查询</button>
    </div>

    <div v-loading="loading" class="report-list">
      <article v-for="row in items" :key="row.id" class="surface report">
        <div class="report-head">
          <h3>{{ row.title || `报告 #${row.id}` }}</h3>
          <span class="source">{{ row.source }}</span>
        </div>
        <p class="meta">
          巡检 ID：{{ row.inspection_id }} · 报告 #{{ row.id }}
          <span v-if="row.digest" class="digest-tag">含钉钉摘要</span>
        </p>
        <p v-if="row.digest" class="digest-preview">{{ row.digest }}</p>
        <div class="actions">
          <button class="btn btn-ghost run" type="button" @click="openDetail(row.id)">详情</button>
          <button class="btn btn-ghost run" type="button" @click="push(row.id)">报告推送</button>
          <button class="btn btn-ghost run" type="button" @click="remove(row.id)">删除</button>
        </div>
      </article>
      <div v-if="!loading && items.length === 0" class="empty surface">暂无报告，请先执行巡检并生成。</div>
    </div>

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

    <el-dialog v-model="genDialog" title="生成报告" width="420px">
      <el-form label-position="top">
        <el-form-item label="巡检 ID">
          <el-input-number v-model="inspectionId" :min="1" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="genDialog = false">取消</button>
        <button class="btn btn-primary" type="button" @click="gen">生成</button>
      </template>
    </el-dialog>

    <el-drawer v-model="detailOpen" title="报告详情" size="640px">
      <div v-loading="detailLoading">
        <h3 v-if="detail">{{ detail.title || `报告 #${detail.id}` }}</h3>
        <div v-if="detail" class="drawer-actions">
          <button class="btn btn-primary run" type="button" @click="push(detail.id)">报告推送</button>
        </div>
        <section v-if="detail?.digest" class="digest-block">
          <h4>钉钉推送摘要（≤200 字）</h4>
          <p class="digest-text">{{ detail.digest }}</p>
          <p class="digest-hint">推送钉钉时仅发送此摘要；下方为平台完整报告。</p>
        </section>
        <h4 v-if="detail" class="full-title">完整报告</h4>
        <pre class="md">{{ detail?.content_md || '' }}</pre>
      </div>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteReport, fetchReports, generateReport, getReport, pushReport } from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = ref({ title: '', inspection_id: 0 })
const genDialog = ref(false)
const inspectionId = ref(1)
const detailOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<any>(null)

async function load() {
  loading.value = true
  try {
    const data = await fetchReports({
      page: page.value,
      page_size: pageSize.value,
      title: filters.value.title || undefined,
      inspection_id: filters.value.inspection_id || undefined,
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

async function gen() {
  try {
    await generateReport(inspectionId.value)
    ElMessage.success('报告已生成')
    genDialog.value = false
    load()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '生成失败')
  }
}

async function openDetail(id: number) {
  detailOpen.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await getReport(id)
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '加载详情失败')
    detailOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

async function remove(id: number) {
  try {
    await ElMessageBox.confirm('确认删除该报告？', '删除确认')
    await deleteReport(id)
    ElMessage.success('已删除')
    load()
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '删除失败')
  }
}

async function push(id: number) {
  try {
    await ElMessageBox.confirm('将把「钉钉推送摘要」（≤200 字）发到 Webhook，完整报告仍仅在平台查看。是否继续？', '报告推送')
    await pushReport(id)
    ElMessage.success('报告已推送')
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.response?.data?.message || e?.message || '推送失败')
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
.report-list {
  display: grid;
  gap: 14px;
}
.report {
  padding: 18px 20px;
}
.report-head {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  margin-bottom: 8px;
}
.report-head h3 {
  margin: 0;
  font-size: 16px;
}
.source {
  font-family: var(--font-display);
  font-size: 12px;
  color: var(--color-accent);
}
.meta {
  margin: 0 0 12px;
  color: var(--color-text-secondary);
  font-size: 13px;
}
.digest-tag {
  margin-left: 8px;
  color: var(--color-accent);
  font-size: 12px;
}
.digest-preview {
  margin: -4px 0 12px;
  padding: 10px 12px;
  background: color-mix(in srgb, var(--color-accent) 8%, transparent);
  border-left: 3px solid var(--color-accent);
  color: var(--color-text);
  font-size: 13px;
  line-height: 1.5;
  white-space: pre-wrap;
}
.digest-block {
  margin: 0 0 18px;
  padding: 12px 14px;
  border: 1px solid color-mix(in srgb, var(--color-accent) 35%, transparent);
}
.digest-block h4,
.full-title {
  margin: 0 0 8px;
  font-size: 14px;
  font-family: var(--font-display);
}
.digest-text {
  margin: 0 0 8px;
  font-size: 14px;
  line-height: 1.55;
  white-space: pre-wrap;
}
.digest-hint {
  margin: 0;
  font-size: 12px;
  color: var(--color-text-secondary);
}
.full-title {
  margin-top: 8px;
}
.actions {
  display: flex;
  gap: 8px;
}
.drawer-actions {
  margin: 8px 0 14px;
}
.run {
  min-height: 32px;
  padding: 0 12px;
  font-size: 13px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  padding: 16px 4px 4px;
}
.md {
  margin: 0;
  white-space: pre-wrap;
  font-family: var(--font-display);
  font-size: 12px;
  line-height: 1.6;
  color: var(--color-text-secondary);
}
.empty {
  padding: 28px;
  color: var(--color-text-secondary);
  text-align: center;
}
</style>
