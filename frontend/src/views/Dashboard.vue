<template>
  <div>
    <div class="banner surface">
      <div>
        <p class="eyebrow"><span class="status-dot" /> Live overview</p>
        <h2 class="section-title">集群健康一览</h2>
        <p class="section-desc">基于最近巡检结果的运维态势。异常会进入告警中心。</p>
      </div>
      <router-link class="btn btn-primary" to="/app/tasks">去执行巡检</router-link>
    </div>

    <div class="kpi-grid">
      <article v-for="item in cards" :key="item.label" class="kpi surface">
        <div class="kpi-label">{{ item.label }}</div>
        <div class="kpi-value">{{ item.value }}</div>
        <div class="bar"><span :style="{ width: item.bar }" /></div>
      </article>
    </div>

    <div class="split">
      <section class="surface pane">
        <h3>趋势预览</h3>
        <p class="section-desc">异常计数示意（stub / 本地演示）</p>
        <svg class="spark" viewBox="0 0 320 100" role="img" aria-label="异常趋势示意折线">
          <polyline
            fill="none"
            stroke="#22c55e"
            stroke-width="2.5"
            points="0,70 40,62 80,66 120,40 160,48 200,28 240,36 280,18 320,24"
          />
          <polyline
            fill="rgba(34,197,94,0.12)"
            stroke="none"
            points="0,100 0,70 40,62 80,66 120,40 160,48 200,28 240,36 280,18 320,24 320,100"
          />
        </svg>
      </section>
      <section class="surface pane">
        <h3>下一步</h3>
        <ul>
          <li>接入或确认至少一个集群</li>
          <li>创建任务并点击「立即执行」</li>
          <li>在告警中心核对异常项</li>
          <li>在报告页生成 Markdown 巡检报告</li>
        </ul>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchDashboard } from '../api'

const cards = ref([
  { label: '集群数', value: 0, bar: '20%' },
  { label: '节点数', value: 0, bar: '20%' },
  { label: '今日巡检', value: 0, bar: '20%' },
  { label: '活跃告警', value: 0, bar: '20%' },
])

onMounted(async () => {
  try {
    const data: any = await fetchDashboard()
    const vals = [
      data.cluster_count || 0,
      data.node_count || 0,
      data.today_inspections || 0,
      data.active_alerts || 0,
    ]
    const max = Math.max(...vals, 1)
    cards.value = [
      { label: '集群数', value: vals[0], bar: `${Math.max(12, (vals[0] / max) * 100)}%` },
      { label: '节点数', value: vals[1], bar: `${Math.max(12, (vals[1] / max) * 100)}%` },
      { label: '今日巡检', value: vals[2], bar: `${Math.max(12, (vals[2] / max) * 100)}%` },
      { label: '活跃告警', value: vals[3], bar: `${Math.max(12, (vals[3] / max) * 100)}%` },
    ]
  } catch {
    // keep zeros when backend offline
  }
})
</script>

<style scoped>
.banner {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  padding: 22px 24px;
  margin-bottom: 20px;
}

.eyebrow {
  display: inline-flex;
  gap: 8px;
  align-items: center;
  margin: 0 0 8px;
  color: var(--color-text-secondary);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 16px;
}

.kpi {
  padding: 18px;
}

.kpi-label {
  color: var(--color-text-secondary);
  font-size: 13px;
  margin-bottom: 8px;
}

.bar {
  margin-top: 14px;
  height: 4px;
  border-radius: 999px;
  background: rgba(51, 65, 85, 0.5);
  overflow: hidden;
}

.bar span {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, #22c55e, #4ade80);
}

.split {
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  gap: 14px;
}

.pane {
  padding: 20px;
}

.pane h3 {
  margin: 0 0 6px;
  font-size: 16px;
}

.spark {
  width: 100%;
  height: 110px;
  margin-top: 12px;
}

ul {
  margin: 14px 0 0;
  padding-left: 18px;
  color: var(--color-text-secondary);
  font-size: 14px;
}

li + li {
  margin-top: 8px;
}

@media (max-width: 960px) {
  .kpi-grid,
  .split {
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 640px) {
  .kpi-grid,
  .split,
  .banner {
    grid-template-columns: 1fr;
    display: grid;
  }
}
</style>
