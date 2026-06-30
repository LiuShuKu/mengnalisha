<script setup>
import { ref, onMounted, computed } from 'vue'
import { useMessage } from 'naive-ui'
import { GetConfig, SaveConfig, TestConnection } from '../../wailsjs/go/main/App'
import PromptSkills from './PromptSkills.vue'

const message = useMessage()
const emit = defineEmits(['go-workbench'])

const cfg = ref({
  baseURL: 'https://api.openai.com/v1',
  apiKey: '',
  model: 'gpt-5.5',
  apiStyle: 'chat',
  reasoningEffort: 'high',
  temperature: 0.3,
  projectPath: '',
})
const testing = ref(false)
const saving = ref(false)

// 模型下拉（仅 OpenAI；仍可输入自定义模型名）
const modelOptions = [
  'codex-auto-review',
  'gpt-5.4',
  'gpt-5.5',
  'gpt-5.3-codex-spark',
  'gpt-5.4-mini',
  'gpt-image-2',
].map(v => ({ label: v, value: v }))

const apiStyleOptions = [
  { label: 'Chat Completions（/chat/completions）', value: 'chat' },
  { label: 'Responses · Codex 风（/responses）', value: 'responses' },
]
const reasoningOptions = [
  { label: '默认（普通模型，不发推理参数）', value: '' },
  { label: '最小 minimal', value: 'minimal' },
  { label: '低 low', value: 'low' },
  { label: '中 medium', value: 'medium' },
  { label: '高 · 高度思考（默认）', value: 'high' },
]

const isReasoning = computed(() => !!cfg.value.reasoningEffort)

onMounted(async () => {
  try {
    const c = await GetConfig()
    if (c) cfg.value = { ...cfg.value, ...c }
  } catch (e) { /* ignore */ }
})

async function test() {
  if (!cfg.value.baseURL || !cfg.value.apiKey || !cfg.value.model) { message.warning('请先填 base_url、API Key、模型名'); return }
  testing.value = true
  try { const r = await TestConnection(cfg.value); message.success('连接成功：模型回复「' + r + '」') }
  catch (e) { message.error('连接失败：' + e) }
  finally { testing.value = false }
}
async function save() {
  saving.value = true
  try { await SaveConfig(cfg.value); message.success('已保存到本地 SQLite') }
  catch (e) { message.error('保存失败：' + e) }
  finally { saving.value = false }
}
</script>

<template>
  <div class="page">
    <header class="page-h">
      <h1>设置</h1>
      <p>凭据、模型、提示词、Skills 只存本机 SQLite <code>%AppData%\align-workbench\data.db</code> —— 独立隔离，不联网上传。</p>
    </header>

    <n-tabs type="line" animated class="tabs">
      <n-tab-pane name="conn" tab="接入与项目">
        <div class="grid">
          <n-card title="模型接入（OpenAI 兼容）" class="card" :bordered="false">
            <n-form label-placement="top" :show-feedback="false">
              <n-form-item label="Base URL">
                <n-input v-model:value="cfg.baseURL" placeholder="https://api.openai.com/v1 或你的代理地址" />
              </n-form-item>
              <div class="hint">软件自动在末尾拼 <code>/chat/completions</code> 或 <code>/responses</code>。</div>

              <n-form-item label="调用方式">
                <n-select v-model:value="cfg.apiStyle" :options="apiStyleOptions" />
              </n-form-item>
              <div class="hint">网关只支持 codex 调用就选 <b>Responses · Codex</b>。两种都走流式输出。</div>

              <n-form-item label="API Key (sk)">
                <n-input v-model:value="cfg.apiKey" type="password" show-password-on="click" placeholder="sk-..." />
              </n-form-item>

              <n-form-item label="模型（默认 gpt-5.5，可输入自定义）">
                <n-select v-model:value="cfg.model" filterable tag :options="modelOptions" placeholder="选择或直接输入模型名" />
              </n-form-item>

              <n-form-item label="推理强度">
                <n-select v-model:value="cfg.reasoningEffort" :options="reasoningOptions" />
              </n-form-item>
              <div class="hint">
                <template v-if="isReasoning">已开启思考（<code>{{ cfg.reasoningEffort }}</code>），推理模型不发 temperature。</template>
                <template v-else>普通模式，按下方温度生成。</template>
              </div>

              <n-form-item v-if="!isReasoning" :label="`生成温度：${cfg.temperature}`">
                <n-slider v-model:value="cfg.temperature" :min="0" :max="1" :step="0.1" />
              </n-form-item>
            </n-form>
          </n-card>

          <n-card title="工作方式" class="card" :bordered="false">
            <div class="tips">
              <strong>输入 → 参考 → 输出</strong>
              <ul>
                <li><b>项目</b>在工作台顶部新建/切换，可建多个</li>
                <li><b>参考</b>在工作台中列管理：本地项目 / HTML / 文字 / 图片，每条可加备注，LLM 自动加载</li>
                <li><b>输出</b>：结果.html + 总结.html；也可生成项目 Skills / 开发文档 / 设计文档</li>
                <li>只动前端，产物独立导出，不写回你的项目</li>
              </ul>
            </div>
          </n-card>
        </div>

        <div class="actions">
          <n-button :loading="testing" @click="test">测试连接</n-button>
          <n-button type="primary" :loading="saving" @click="save">保存设置</n-button>
          <n-button text type="primary" @click="emit('go-workbench')">→ 去工作台</n-button>
        </div>
      </n-tab-pane>

      <n-tab-pane name="prompt" tab="提示词 & Skills">
        <PromptSkills />
      </n-tab-pane>
    </n-tabs>
  </div>
</template>

<style scoped>
.page { height: 100%; overflow-y: auto; padding: 26px 34px; }
.page-h h1 { font-size: 22px; }
.page-h p { color: #8a90a0; font-size: 13px; margin-top: 6px; }
.page-h code, .hint code { background: rgba(236,138,115,.12); padding: 1px 6px; border-radius: 4px; font-size: 12px; color: #CC6A52; }
.tabs { margin-top: 14px; }
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; margin-top: 8px; }
.card { box-shadow: 0 4px 22px rgba(0,0,0,.06); border-radius: 14px; }
.hint { color: #8a90a0; font-size: 12px; margin: -2px 0 14px; }
.hint b { color: #CC6A52; }
.tips { margin-top: 18px; background: rgba(236,138,115,.07); border: 1px solid rgba(236,138,115,.2); border-radius: 14px; padding: 14px 16px; }
.tips strong { color: #CC6A52; font-size: 13px; }
.tips ul { margin: 8px 0 0 18px; }
.tips li { font-size: 12.5px; color: #8a90a0; margin: 4px 0; }
.actions { display: flex; gap: 12px; align-items: center; margin-top: 22px; }
@media (max-width: 1080px) { .grid { grid-template-columns: 1fr; } }
</style>
