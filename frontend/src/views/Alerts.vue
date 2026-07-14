<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">告警中心</h2>
        <p class="section-desc">巡检命中异常规则后生成的告警记录。</p>
      </div>
    </div>
    <div class="surface table-wrap">
      <el-table :data="items" v-loading="loading" empty-text="暂无告警">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="level" label="级别" width="120">
          <template #default="{ row }">
            <span class="level" :class="row.level">{{ row.level }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="rule_type" label="规则" />
        <el-table-column prop="content" label="内容" />
        <el-table-column prop="status" label="状态" width="100" />
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchAlerts } from '../api'

const items = ref<any[]>([])
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    const data: any = await fetchAlerts()
    items.value = data.items || []
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.table-wrap {
  padding: 8px 12px 12px;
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
