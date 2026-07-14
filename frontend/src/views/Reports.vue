<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检报告</h2>
        <p class="section-desc">基于巡检记录生成结构化报告（当前为模板降级）。</p>
      </div>
      <div class="gen">
        <el-input-number v-model="inspectionId" :min="1" />
        <button class="btn btn-primary" type="button" @click="gen">生成报告</button>
      </div>
    </div>

    <div class="report-list">
      <article v-for="row in items" :key="row.id" class="surface report">
        <div class="report-head">
          <h3>{{ row.title || `报告 #${row.id}` }}</h3>
          <span class="source">{{ row.source }}</span>
        </div>
        <pre class="md">{{ row.content_md }}</pre>
      </article>
      <div v-if="!loading && items.length === 0" class="empty surface">暂无报告，请先执行巡检并生成。</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { fetchReports, generateReport } from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const inspectionId = ref(1)

async function load() {
  loading.value = true
  try {
    const data: any = await fetchReports()
    items.value = data.items || []
  } finally {
    loading.value = false
  }
}

async function gen() {
  await generateReport(inspectionId.value)
  ElMessage.success('报告已生成')
  load()
}

onMounted(load)
</script>

<style scoped>
.gen {
  display: flex;
  gap: 10px;
  align-items: center;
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
  margin-bottom: 12px;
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
