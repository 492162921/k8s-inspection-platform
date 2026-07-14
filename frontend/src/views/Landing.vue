<template>
  <div class="landing">
    <div class="hero-plane" aria-hidden="true">
      <div class="grid-lines" />
      <div class="radar" />
    </div>

    <header class="nav">
      <div class="brand">
        <span class="mark" aria-hidden="true" />
        <div>
          <strong>曜石巡检</strong>
          <small>KubePulse</small>
        </div>
      </div>
      <nav class="nav-links">
        <a href="#metrics">指标</a>
        <a href="#how">工作流</a>
        <router-link to="/login">登录</router-link>
        <router-link class="btn btn-primary" to="/login">进入控制台</router-link>
      </nav>
    </header>

    <section class="hero">
      <div class="hero-copy">
        <p class="eyebrow"><span class="status-dot" /> 系统就绪 · 只读巡检</p>
        <h1 class="brand-hero">曜石巡检</h1>
        <p class="lede">多集群健康状态一眼看清。规则定时判定，异常即时告警，报告自动成文。</p>
        <div class="cta-row">
          <router-link class="btn btn-primary" to="/login">立即开始巡检</router-link>
          <a class="btn btn-ghost" href="#how">查看工作流</a>
        </div>
      </div>
    </section>

    <section id="metrics" class="metrics">
      <div class="metric">
        <div class="kpi-value">7</div>
        <div class="label">一期核心模块</div>
      </div>
      <div class="metric">
        <div class="kpi-value">5</div>
        <div class="label">内置巡检规则</div>
      </div>
      <div class="metric">
        <div class="kpi-value">≈6×</div>
        <div class="label">AI 协同效率提升</div>
      </div>
      <div class="metric">
        <div class="kpi-value">100%</div>
        <div class="label">自动化测试通过率</div>
      </div>
    </section>

    <section id="how" class="how">
      <div class="how-head">
        <h2 class="section-title">从接入到报告，四步闭环</h2>
        <p class="section-desc">对齐 Real-Time / Operations Landing：先看状态，再看方法，最后行动。</p>
      </div>
      <ol class="steps">
        <li>
          <span class="step-code">01</span>
          <div>
            <h3>接入集群</h3>
            <p>上传 kubeconfig，只读连接节点与 Pod 视图。</p>
          </div>
        </li>
        <li>
          <span class="step-code">02</span>
          <div>
            <h3>配置规则</h3>
            <p>CPU / 内存水位、Pod 重启与 NotReady 状态阈值可调。</p>
          </div>
        </li>
        <li>
          <span class="step-code">03</span>
          <div>
            <h3>执行巡检</h3>
            <p>立即执行或 Cron 调度，异常自动写入告警中心。</p>
          </div>
        </li>
        <li>
          <span class="step-code">04</span>
          <div>
            <h3>生成报告</h3>
            <p>模板或 AI 生成巡检总结，支持一键导出 Markdown。</p>
          </div>
        </li>
      </ol>
    </section>

    <section class="bottom-cta">
      <h2 class="section-title">用自然语言驱动运维巡检工程</h2>
      <p class="section-desc">默认账号 admin / admin123，本地即可完整体验。</p>
      <router-link class="btn btn-primary" to="/login">进入控制台</router-link>
    </section>

    <footer class="footer">
      <span>曜石巡检 KubePulse</span>
      <span>Vibe Coding 实践项目</span>
    </footer>
  </div>
</template>

<style scoped>
.landing {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  color: var(--color-foreground);
}

.hero-plane {
  position: absolute;
  inset: 0;
  z-index: 0;
  background:
    radial-gradient(ellipse 80% 55% at 70% 10%, rgba(34, 197, 94, 0.16), transparent 55%),
    radial-gradient(ellipse 50% 40% at 10% 80%, rgba(56, 189, 248, 0.08), transparent 50%),
    linear-gradient(180deg, #020617 0%, #0b1220 55%, #020617 100%);
}

.grid-lines {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(148, 163, 184, 0.05) 1px, transparent 1px),
    linear-gradient(90deg, rgba(148, 163, 184, 0.05) 1px, transparent 1px);
  background-size: 48px 48px;
  mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.7), transparent 80%);
}

.radar {
  position: absolute;
  right: -8%;
  top: 8%;
  width: min(58vw, 640px);
  aspect-ratio: 1;
  border-radius: 50%;
  border: 1px solid rgba(34, 197, 94, 0.2);
  background:
    repeating-radial-gradient(circle at center, transparent 0 38px, rgba(34, 197, 94, 0.06) 38px 39px);
  animation: pulse 8s var(--ease) infinite;
}

@keyframes pulse {
  0%,
  100% {
    opacity: 0.45;
    transform: scale(1);
  }
  50% {
    opacity: 0.85;
    transform: scale(1.03);
  }
}

.nav,
.hero,
.metrics,
.how,
.bottom-cta,
.footer {
  position: relative;
  z-index: 1;
}

.nav {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px clamp(20px, 5vw, 64px);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.brand strong {
  display: block;
  font-family: var(--font-display);
  font-size: 16px;
}

.brand small {
  color: var(--color-text-secondary);
  font-size: 12px;
}

.mark {
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: linear-gradient(145deg, #22c55e, #0f172a);
  border: 1px solid rgba(34, 197, 94, 0.5);
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 18px;
  color: var(--color-text-secondary);
  font-size: 14px;
}

.nav-links a:hover {
  color: var(--color-foreground);
}

.hero {
  min-height: calc(100vh - 84px);
  display: flex;
  align-items: flex-end;
  padding: 0 clamp(20px, 5vw, 64px) clamp(48px, 8vh, 96px);
}

.hero-copy {
  max-width: 680px;
}

.eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 18px;
  color: var(--color-text-secondary);
  font-size: 13px;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.brand-hero {
  margin: 0;
  font-size: clamp(48px, 9vw, 88px);
  line-height: 0.95;
  letter-spacing: -0.04em;
}

.lede {
  margin: 18px 0 28px;
  max-width: 34ch;
  color: var(--color-text-secondary);
  font-size: clamp(16px, 2vw, 19px);
}

.cta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 1px;
  background: var(--color-border-subtle);
  border-top: 1px solid var(--color-border-subtle);
  border-bottom: 1px solid var(--color-border-subtle);
}

.metric {
  background: rgba(2, 6, 23, 0.85);
  padding: 28px clamp(16px, 3vw, 36px);
}

.label {
  margin-top: 8px;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.how,
.bottom-cta {
  padding: clamp(48px, 8vw, 96px) clamp(20px, 5vw, 64px);
}

.how-head {
  max-width: 560px;
  margin-bottom: 36px;
}

.steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.steps li {
  display: flex;
  gap: 16px;
  padding: 22px;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border-subtle);
  background: rgba(26, 30, 47, 0.45);
  transition: border-color var(--duration) var(--ease), transform var(--duration) var(--ease);
}

.steps li:hover {
  border-color: rgba(34, 197, 94, 0.45);
  transform: translateY(-2px);
}

.step-code {
  font-family: var(--font-display);
  color: var(--color-accent);
  font-size: 14px;
}

.steps h3 {
  margin: 0 0 6px;
  font-size: 16px;
}

.steps p {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 14px;
}

.bottom-cta {
  border-top: 1px solid var(--color-border-subtle);
  text-align: left;
}

.bottom-cta .btn {
  margin-top: 24px;
}

.footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 24px clamp(20px, 5vw, 64px) 36px;
  color: var(--color-text-tertiary);
  font-size: 12px;
  border-top: 1px solid var(--color-border-subtle);
}

@media (max-width: 900px) {
  .nav-links a:not(.btn) {
    display: none;
  }
  .metrics {
    grid-template-columns: 1fr 1fr;
  }
  .steps {
    grid-template-columns: 1fr;
  }
  .radar {
    opacity: 0.35;
  }
}
</style>
