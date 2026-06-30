<script setup>
const flow = [
  { t: '建项目', d: '可建多个，独立配置与历史' },
  { t: '加参考', d: '本地项目 / HTML / 文字 / 图片，可加备注' },
  { t: '填输入', d: '需求或原始内容（可导入 HTML/文本）' },
  { t: '模型生成', d: '默认 gpt-5.5 高度思考，流式输出' },
  { t: '预览 / 归档 / 导出', d: '结果与总结，存本地 SQLite' },
]
const outs = [
  { n: '结', t: '结果.html', d: '最终产物界面，对齐参考项目风格' },
  { n: '总', t: '总结.html', d: '做了什么 / 变更点 / 注意 / 待确认' },
  { n: '档', t: '项目文档', d: '可生成 Skills / 开发文档 / 设计文档' },
]
</script>

<template>
  <div class="page">
    <header class="page-h">
      <h1>关于</h1>
      <p>萌娜丽莎 · 原型对齐工作台 —— 通用的「输入 → 参考 → 输出」工作台：把本地项目 / 原型 / 资料作为参考，结合输入，产出对齐既有风格的结果与文档。</p>
    </header>

    <n-card title="它怎么工作" :bordered="false" class="card">
      <div class="flow">
        <template v-for="(f, i) in flow" :key="i">
          <div class="node">
            <div class="idx">{{ i + 1 }}</div>
            <strong>{{ f.t }}</strong>
            <span>{{ f.d }}</span>
          </div>
          <div v-if="i < flow.length - 1" class="arrow">→</div>
        </template>
      </div>
    </n-card>

    <n-card title="产出（3 个）" :bordered="false" class="card">
      <div class="outs">
        <div v-for="o in outs" :key="o.n" class="out">
          <div class="badge">{{ o.n }}</div>
          <div><strong>{{ o.t }}</strong><span>{{ o.d }}</span></div>
        </div>
      </div>
    </n-card>

    <n-card title="边界与隔离" :bordered="false" class="card">
      <ul class="rules">
        <li><b>多项目</b>：可建多个项目，每个项目独立的参考、输出历史。</li>
        <li><b>多源参考</b>：本地项目目录（自动摘要结构+关键文件）/ HTML / 文字 / 图片（多模态），每条可加备注，LLM 自动加载。</li>
        <li><b>独立运行</b>：提示词与 Skills 全部内置，与 Claude / Codex 的 skills 互不影响。默认 <code>gpt-5.5 · 高度思考</code>，支持 <code>Chat</code> 与 <code>Responses·Codex</code> 调用，均<b>流式</b>。</li>
        <li><b>可调</b>：设置里编辑系统提示词、增删 Skills、排执行顺序、启停。</li>
        <li><b>全本地</b>：项目、参考、历史、凭据只存本机 SQLite <code>%AppData%\align-workbench\data.db</code>，不联网上传。</li>
      </ul>
    </n-card>

    <p class="foot">v2.0 · 通用「输入·参考·输出」 · Wails + Vue3 + Naive UI + SQLite · 2026</p>
  </div>
</template>

<style scoped>
.page { height: 100%; overflow-y: auto; padding: 28px 34px; max-width: 1000px; }
.page-h h1 { font-size: 22px; }
.page-h p { color: #8a90a0; font-size: 13px; margin-top: 6px; line-height: 1.7; }
.card { box-shadow: 0 4px 22px rgba(0,0,0,.06); border-radius: 14px; margin-top: 18px; }
.flow { display: flex; align-items: stretch; gap: 10px; flex-wrap: wrap; }
.node { flex: 1; min-width: 140px; background: rgba(128,128,128,.05); border: 1px solid rgba(128,128,128,.13); border-radius: 15px; padding: 14px; display: flex; flex-direction: column; gap: 4px; }
.node .idx { width: 24px; height: 24px; border-radius: 7px; background: linear-gradient(135deg,#EC8A73,#F4B59B); color: #fff; display: grid; place-items: center; font-size: 13px; margin-bottom: 4px; }
.node strong { font-size: 13.5px; }
.node span { font-size: 12px; color: #8a90a0; }
.arrow { display: flex; align-items: center; color: #CC6A52; font-weight: bold; }
.outs { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; }
.out { display: flex; gap: 12px; align-items: flex-start; background: rgba(128,128,128,.05); border: 1px solid rgba(128,128,128,.13); border-radius: 15px; padding: 14px; }
.out .badge { width: 30px; height: 30px; border-radius: 9px; background: linear-gradient(135deg,#EC8A73,#F4B59B); color: #fff; display: grid; place-items: center; font-size: 15px; flex: 0 0 auto; }
.out strong { display: block; font-size: 14px; }
.out span { font-size: 12px; color: #8a90a0; }
.rules { margin-left: 18px; }
.rules li { font-size: 13.5px; color: #9aa0ad; margin: 7px 0; }
.rules b { color: #CC6A52; }
.rules code { background: rgba(236,138,115,.12); padding: 1px 6px; border-radius: 4px; color: #CC6A52; font-size: 12px; }
.foot { color: #8a90a0; font-size: 12px; margin-top: 22px; text-align: center; }
@media (max-width: 900px) { .outs { grid-template-columns: 1fr; } }
</style>
