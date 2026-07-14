<template>
  <div>
    <div class="toolbar">
      <div>
        <h2 class="section-title">巡检任务</h2>
        <p class="section-desc">创建任务后可立即执行，闭环生成告警与报告。</p>
      </div>
      <button class="btn btn-primary" type="button" @click="showCreate = true">创建任务</button>
    </div>

    <div class="surface table-wrap">
      <el-table :data="items" v-loading="loading" empty-text="暂无任务">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="cron_expr" label="Cron" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <button class="btn btn-ghost run" type="button" @click="run(row.id)">立即执行</button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="showCreate" title="创建任务" width="480px">
      <el-form label-position="top">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="集群ID"><el-input-number v-model="form.cluster_id" :min="1" /></el-form-item>
        <el-form-item label="Cron"><el-input v-model="form.cron_expr" placeholder="*/5 * * * *" /></el-form-item>
        <el-form-item label="规则IDs"><el-input v-model="ruleIdsText" placeholder="1,2,3" /></el-form-item>
      </el-form>
      <template #footer>
        <button class="btn btn-ghost" type="button" @click="showCreate = false">取消</button>
        <button class="btn btn-primary" type="button" @click="create">确定</button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { createTask, fetchTasks, runTask } from '../api'

const items = ref<any[]>([])
const loading = ref(false)
const showCreate = ref(false)
const form = ref({ name: '', cluster_id: 1, cron_expr: '*/5 * * * *' })
const ruleIdsText = ref('1,2,3,4,5')

async function load() {
  loading.value = true
  try {
    const data: any = await fetchTasks()
    items.value = data.items || []
  } finally {
    loading.value = false
  }
}

async function create() {
  const rule_ids = ruleIdsText.value
    .split(',')
    .map((s) => Number(s.trim()))
    .filter(Boolean)
  await createTask({ ...form.value, rule_ids })
  ElMessage.success('任务已创建')
  showCreate.value = false
  load()
}

async function run(id: number) {
  const res: any = await runTask(id)
  ElMessage.success(`巡检完成，异常 ${res.anomaly_count} 项`)
}

onMounted(load)
</script>

<style scoped>
.table-wrap {
  padding: 8px 12px 12px;
}
.run {
  min-height: 32px;
  padding: 0 12px;
  font-size: 13px;
}
</style>
