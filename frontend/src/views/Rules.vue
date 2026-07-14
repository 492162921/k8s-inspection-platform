<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检规则</h2>
        <p class="section-desc">内置规则库：水位、重启次数、节点与 Pod 状态。</p>
      </div>
    </div>
    <div class="surface table-wrap">
      <el-table :data="rules" v-loading="loading" empty-text="暂无规则">
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="rule_type" label="类型" />
        <el-table-column prop="threshold" label="阈值" width="100" />
        <el-table-column prop="enabled" label="启用" width="100">
          <template #default="{ row }">
            <el-tag :type="row.enabled ? 'success' : 'info'" effect="dark" round>
              {{ row.enabled ? 'ON' : 'OFF' }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchRules } from '../api'

const rules = ref<any[]>([])
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    rules.value = (await fetchRules()) as any[]
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.table-wrap {
  padding: 8px 12px 12px;
}
</style>
