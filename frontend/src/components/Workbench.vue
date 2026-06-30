<script setup>
import { ref, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useMessage, useDialog } from 'naive-ui'
import {
  FolderOpenOutline, DocumentTextOutline, SparklesOutline, DownloadOutline,
  AddOutline, TrashOutline, CreateOutline, ImageOutline, FileTrayFullOutline,
  PencilOutline, FlashOutline, CubeOutline, BookOutline, ColorPaletteOutline,
} from '@vicons/ionicons5'
import {
  GetConfig, ListProjects, CreateProject, UpdateProject, DeleteProject,
  ListRefs, AddPathRef, AddFileRef, AddTextRef, UpdateRefNote, DeleteRef,
  ImportInputFile, ImportInputFolder, Generate, ExportOutputs,
} from '../../wailsjs/go/main/App'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'

const message = useMessage()
const dialog = useDialog()

const modelLabel = ref('gpt-5.5')
const effortLabel = ref('高度思考')
const effortMap = { '': '普通', minimal: '最小', low: '低', medium: '中', high: '高度思考' }

const projects = ref([])
const pid = ref(null)
const currentProject = computed(() => projects.value.find(p => p.id === pid.value) || null)

const refs = ref([])
const inputText = ref('')
const inputHTML = ref('')
const inputFileName = ref('')

const mode = ref('result')
const modeOptions = [
  { label: '结果 + 总结', value: 'result', icon: SparklesOutline },
  { label: '项目 Skills', value: 'skills', icon: CubeOutline },
  { label: '开发文档', value: 'devdoc', icon: BookOutline },
  { label: '设计文档', value: 'designdoc', icon: ColorPaletteOutline },
]

const generating = ref(false)
const streamText = ref('')
const consoleEl = ref(null)
const result = ref(null)
const outTab = ref('result')

// 文字参考 / 项目 弹窗
const showText = ref(false)
const textForm = ref({ name: '', content: '', note: '' })
const showProj = ref(false)
const projForm = ref({ id: 0, name: '', description: '' })
const projIsNew = ref(true)

watch(streamText, async () => { await nextTick(); if (consoleEl.value) consoleEl.value.scrollTop = consoleEl.value.scrollHeight })
watch(pid, (v) => { if (v != null) { localStorage.setItem('pid', v); loadRefs(); result.value = null } })

onMounted(async () => {
  EventsOn('gen:start', () => { streamText.value = '' })
  EventsOn('gen:delta', (p) => { streamText.value += p })
  EventsOn('gen:error', () => {})
  EventsOn('gen:done', () => {})
  try {
    const c = await GetConfig()
    modelLabel.value = c?.model || 'gpt-5.5'
    effortLabel.value = effortMap[c?.reasoningEffort ?? 'high'] ?? '普通'
  } catch (e) {}
  await loadProjects()
})
onBeforeUnmount(() => { EventsOff('gen:start'); EventsOff('gen:delta'); EventsOff('gen:error'); EventsOff('gen:done') })

async function loadProjects() {
  projects.value = (await ListProjects()) || []
  if (!projects.value.length) { pid.value = null; refs.value = []; return }
  const saved = Number(localStorage.getItem('pid'))
  pid.value = projects.value.find(p => p.id === saved) ? saved : projects.value[0].id
  await loadRefs()
}
async function loadRefs() {
  if (pid.value == null) { refs.value = []; return }
  refs.value = (await ListRefs(pid.value)) || []
}

/* 项目 */
function openNewProj() { projIsNew.value = true; projForm.value = { id: 0, name: '', description: '' }; showProj.value = true }
function openEditProj() {
  if (!currentProject.value) return
  projIsNew.value = false
  projForm.value = { ...currentProject.value }
  showProj.value = true
}
async function saveProj() {
  if (!projForm.value.name.trim()) { message.warning('项目名不能为空'); return }
  try {
    if (projIsNew.value) {
      const id = await CreateProject(projForm.value.name, projForm.value.description)
      await loadProjects(); pid.value = id
    } else {
      await UpdateProject({ ...projForm.value })
      await loadProjects()
    }
    showProj.value = false
    message.success('已保存')
  } catch (e) { message.error('保存失败：' + e) }
}
function delProj() {
  if (!currentProject.value) return
  dialog.warning({
    title: '删除项目', content: `删除「${currentProject.value.name}」及其参考、历史？不可恢复。`,
    positiveText: '删除', negativeText: '取消',
    onPositiveClick: async () => {
      try { await DeleteProject(pid.value); localStorage.removeItem('pid'); await loadProjects(); message.success('已删除') }
      catch (e) { message.error('删除失败：' + e) }
    },
  })
}

/* 参考 */
async function addPath() {
  try { const r = await AddPathRef(pid.value, ''); if (r && r.id) { refs.value.push(r); message.success('已添加本地项目') } }
  catch (e) { message.error('失败：' + e) }
}
async function addFile() {
  try { const r = await AddFileRef(pid.value, ''); if (r && r.id) { refs.value.push(r); message.success('已添加：' + r.name) } }
  catch (e) { message.error('失败：' + e) }
}
function openText() { textForm.value = { name: '', content: '', note: '' }; showText.value = true }
async function saveText() {
  if (!textForm.value.content.trim()) { message.warning('内容不能为空'); return }
  try {
    const r = await AddTextRef(pid.value, textForm.value.name, textForm.value.content, textForm.value.note)
    refs.value.push(r); showText.value = false; message.success('已添加文字参考')
  } catch (e) { message.error('失败：' + e) }
}
async function saveNote(r) { try { await UpdateRefNote(r.id, r.note || '') } catch (e) {} }
function delRef(r) {
  dialog.warning({
    title: '删除参考', content: `删除「${r.name}」？`, positiveText: '删除', negativeText: '取消',
    onPositiveClick: async () => { try { await DeleteRef(r.id); refs.value = refs.value.filter(x => x.id !== r.id) } catch (e) { message.error('失败：' + e) } },
  })
}
const refIcon = (t) => ({ path: FolderOpenOutline, html: DocumentTextOutline, image: ImageOutline, text: FileTrayFullOutline }[t] || DocumentTextOutline)

/* 输入 */
async function importInput() {
  try {
    const f = await ImportInputFile()
    if (!f || !f.name) return
    if (f.type === 'html') { inputHTML.value = f.content; inputFileName.value = f.name }
    else { inputText.value = (inputText.value ? inputText.value + '\n\n' : '') + f.content; inputFileName.value = f.name }
    message.success('已载入输入：' + f.name)
  } catch (e) { message.error('失败：' + e) }
}
async function importInputFolder() {
  try {
    const f = await ImportInputFolder()
    if (!f || !f.name) return
    inputHTML.value = f.content
    inputFileName.value = '📁 ' + f.name
    message.success('已载入文件夹：' + f.name)
  } catch (e) { message.error('失败：' + e) }
}
function clearInputFile() { inputHTML.value = ''; inputFileName.value = '' }

/* 生成 */
async function generate() {
  if (pid.value == null) { message.warning('请先新建/选择项目'); return }
  generating.value = true; result.value = null; streamText.value = ''
  try {
    const r = await Generate({ projectId: pid.value, mode: mode.value, inputText: inputText.value, inputHTML: inputHTML.value })
    result.value = r
    outTab.value = 'result'
    message.success('生成完成，已归档')
  } catch (e) { message.error('生成失败：' + e) }
  finally { generating.value = false }
}
async function exportOut() {
  if (!result.value) { message.warning('请先生成'); return }
  try {
    const dir = await ExportOutputs({
      title: currentProject.value?.name || '输出', mode: result.value.mode,
      resultHTML: result.value.resultHTML, summaryHTML: result.value.summaryHTML, doc: result.value.doc,
    })
    if (dir) message.success('已导出到：' + dir)
  } catch (e) { message.error('导出失败：' + e) }
}

const isResultMode = computed(() => (result.value?.mode || mode.value) === 'result')
</script>

<template>
  <div class="wb">
    <!-- 顶栏：项目 + 模式 + 生成 -->
    <div class="wb-top">
      <div class="proj">
        <n-select v-model:value="pid" :options="projects.map(p => ({ label: p.name, value: p.id }))"
          style="width: 200px" placeholder="选择项目" />
        <n-button quaternary circle size="small" title="新建项目" @click="openNewProj"><n-icon :component="AddOutline" /></n-button>
        <n-button quaternary circle size="small" title="编辑项目" @click="openEditProj"><n-icon :component="CreateOutline" /></n-button>
        <n-button quaternary circle size="small" title="删除项目" @click="delProj"><n-icon :component="TrashOutline" /></n-button>
      </div>
      <div class="ops">
        <n-select v-model:value="mode" :options="modeOptions.map(m => ({ label: m.label, value: m.value }))" style="width: 150px" size="small" />
        <span class="model-chip"><n-icon :component="FlashOutline" size="13" />{{ modelLabel }} · {{ effortLabel }}</span>
        <n-button type="primary" :loading="generating" @click="generate">
          <template #icon><n-icon :component="SparklesOutline" /></template>生成
        </n-button>
        <n-button secondary :disabled="!result" @click="exportOut">
          <template #icon><n-icon :component="DownloadOutline" /></template>导出
        </n-button>
      </div>
    </div>

    <!-- 三屏 -->
    <div class="cols">
      <!-- 输入 -->
      <section class="col">
        <div class="col-h"><span class="badge in">输入</span>需求 / 原始内容</div>
        <div class="col-body">
          <n-input v-model:value="inputText" type="textarea" placeholder="描述你要做什么；或粘贴原始内容…"
            :autosize="{ minRows: 8 }" />
          <div class="in-file" v-if="inputFileName">
            <n-icon :component="DocumentTextOutline" size="14" /><span>{{ inputFileName }}</span>
            <button class="x" @click="clearInputFile">×</button>
          </div>
          <div class="in-imports">
            <n-button block dashed @click="importInput">
              <template #icon><n-icon :component="DocumentTextOutline" /></template>导入文件
            </n-button>
            <n-button block dashed @click="importInputFolder">
              <template #icon><n-icon :component="FolderOpenOutline" /></template>导入文件夹
            </n-button>
          </div>
        </div>
      </section>

      <!-- 参考 -->
      <section class="col">
        <div class="col-h"><span class="badge ref">参考</span>本地项目 / HTML / 文字 / 图片 <span class="cnt">{{ refs.length }}</span></div>
        <div class="ref-add">
          <n-button size="tiny" tertiary @click="addPath"><template #icon><n-icon :component="FolderOpenOutline" /></template>本地项目</n-button>
          <n-button size="tiny" tertiary @click="addFile"><template #icon><n-icon :component="ImageOutline" /></template>文件/图片</n-button>
          <n-button size="tiny" tertiary @click="openText"><template #icon><n-icon :component="PencilOutline" /></template>文字</n-button>
        </div>
        <div class="col-body refs">
          <div v-if="!refs.length" class="empty-s">还没有参考。LLM 会自动加载这里的资料作为上下文。</div>
          <div v-for="r in refs" :key="r.id" class="ref-card">
            <div class="ref-top">
              <n-icon :component="refIcon(r.type)" size="15" />
              <strong>{{ r.name }}</strong>
              <span class="ty">{{ r.type }}</span>
              <button class="x" @click="delRef(r)"><n-icon :component="TrashOutline" size="14" /></button>
            </div>
            <img v-if="r.type === 'image'" :src="r.content" class="ref-img" />
            <div v-else-if="r.type === 'path'" class="ref-path">{{ r.content }}</div>
            <input class="ref-note" v-model="r.note" placeholder="备注（给 LLM 的说明）…" @blur="saveNote(r)" />
          </div>
        </div>
      </section>

      <!-- 输出 -->
      <section class="col out">
        <div class="col-h">
          <span class="badge ou">输出</span>
          <template v-if="isResultMode">
            <n-tabs v-model:value="outTab" type="segment" size="small" style="max-width:230px">
              <n-tab name="result">结果.html</n-tab>
              <n-tab name="summary">总结.html</n-tab>
            </n-tabs>
          </template>
          <span v-else>{{ modeOptions.find(m => m.value === (result?.mode || mode))?.label }}.html</span>
        </div>
        <div class="col-body stage">
          <div v-if="!result && !generating" class="empty-s big">
            <n-icon :component="SparklesOutline" size="40" />
            <p>填好输入与参考，选模式点「生成」。<br>结果会以可预览的 HTML 出现在这里。</p>
          </div>

          <template v-if="result && !generating">
            <iframe v-if="isResultMode" v-show="outTab === 'result'" class="frame" :srcdoc="result.resultHTML"></iframe>
            <iframe v-if="isResultMode" v-show="outTab === 'summary'" class="frame doc" :srcdoc="result.summaryHTML"></iframe>
            <iframe v-if="!isResultMode" class="frame doc" :srcdoc="result.doc"></iframe>
          </template>

          <div v-if="generating" class="console">
            <div class="console-h"><span class="dot"></span>{{ modelLabel }} · {{ effortLabel }} 生成中…<span class="cnt2">{{ streamText.length }} 字</span></div>
            <pre ref="consoleEl" class="console-body">{{ streamText || '连接模型，等待首个 token…' }}</pre>
          </div>
        </div>
      </section>
    </div>

    <!-- 文字参考弹窗 -->
    <n-modal v-model:show="showText" preset="card" title="添加文字参考" style="width:560px">
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="标题"><n-input v-model:value="textForm.name" placeholder="如：接口字段说明 / 客户要求" /></n-form-item>
        <n-form-item label="内容"><n-input v-model:value="textForm.content" type="textarea" :autosize="{ minRows: 5, maxRows: 12 }" /></n-form-item>
        <n-form-item label="备注"><n-input v-model:value="textForm.note" placeholder="可选" /></n-form-item>
      </n-form>
      <template #footer><div class="row-end"><n-button @click="showText = false">取消</n-button><n-button type="primary" @click="saveText">添加</n-button></div></template>
    </n-modal>

    <!-- 项目弹窗 -->
    <n-modal v-model:show="showProj" preset="card" :title="projIsNew ? '新建项目' : '编辑项目'" style="width:520px">
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="项目名"><n-input v-model:value="projForm.name" placeholder="如：拼得到 / 某客户官网" /></n-form-item>
        <n-form-item label="说明"><n-input v-model:value="projForm.description" type="textarea" :autosize="{ minRows: 2, maxRows: 5 }" placeholder="这个项目是做什么的" /></n-form-item>
      </n-form>
      <template #footer><div class="row-end"><n-button @click="showProj = false">取消</n-button><n-button type="primary" @click="saveProj">保存</n-button></div></template>
    </n-modal>
  </div>
</template>

<style scoped>
.wb { display: flex; flex-direction: column; height: 100%; }
.wb-top { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 18px; border-bottom: 1px solid rgba(180,150,135,.2); background: rgba(255,255,255,.4); }
.proj { display: flex; align-items: center; gap: 4px; }
.ops { display: flex; align-items: center; gap: 10px; }
.model-chip { display: inline-flex; align-items: center; gap: 5px; font-size: 11.5px; color: #CC6A52; background: rgba(236,138,115,.13); border: 1px solid rgba(236,138,115,.28); padding: 4px 10px; border-radius: 20px; white-space: nowrap; }

.cols { flex: 1; display: flex; gap: 0; overflow: hidden; }
.col { flex: 1; display: flex; flex-direction: column; min-width: 0; border-right: 1px solid rgba(180,150,135,.16); }
.col.out { flex: 1.5; border-right: 0; background: rgba(180,150,135,.05); }
.col-h { display: flex; align-items: center; gap: 9px; padding: 13px 16px; font-size: 13px; color: #8a766c; border-bottom: 1px solid rgba(180,150,135,.16); }
.badge { font-size: 11px; font-weight: 700; color: #fff; padding: 2px 9px; border-radius: 20px; }
.badge.in { background: linear-gradient(135deg,#F2997F,#F4B59B); }
.badge.ref { background: linear-gradient(135deg,#EEA98C,#F3C4A6); }
.badge.ou { background: linear-gradient(135deg,#EC8A73,#D97559); }
.col-h .cnt { margin-left: auto; background: rgba(236,138,115,.15); color: #CC6A52; font-size: 11px; padding: 1px 8px; border-radius: 10px; }
.col-body { flex: 1; overflow-y: auto; padding: 14px 16px; }

.in-imports { display: flex; gap: 8px; margin-top: 10px; }
.in-file { display: flex; align-items: center; gap: 6px; margin-top: 10px; font-size: 12px; color: #CC6A52; background: rgba(236,138,115,.1); border: 1px solid rgba(236,138,115,.25); border-radius: 8px; padding: 6px 10px; }
.in-file .x { margin-left: auto; border: 0; background: transparent; color: #c98; font-size: 16px; cursor: pointer; }

.ref-add { display: flex; gap: 6px; padding: 10px 16px 0; flex-wrap: wrap; }
.refs { padding-top: 12px; }
.ref-card { background: #fff; border: 1px solid rgba(180,150,135,.2); border-radius: 14px; padding: 11px 12px; margin-bottom: 10px; }
.ref-top { display: flex; align-items: center; gap: 7px; }
.ref-top strong { font-size: 13px; flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ref-top .ty { font-size: 10px; color: #b18; background: rgba(236,138,115,.12); color: #c07; padding: 1px 7px; border-radius: 6px; }
.ref-top .x { border: 0; background: transparent; color: #bba; cursor: pointer; padding: 2px; display: grid; }
.ref-top .x:hover { color: #E93323; }
.ref-img { width: 100%; border-radius: 9px; margin: 8px 0; max-height: 130px; object-fit: cover; }
.ref-path { font-size: 11px; color: #998; font-family: ui-monospace, monospace; margin: 7px 0; word-break: break-all; }
.ref-note { width: 100%; border: 0; border-top: 1px dashed rgba(180,150,135,.25); margin-top: 8px; padding-top: 7px; font-size: 12px; background: transparent; color: #6a5; color: #7a675e; outline: none; }
.ref-note::placeholder { color: #c3b4ab; }

.empty-s { color: #b3a097; font-size: 12.5px; line-height: 1.7; padding: 10px 4px; }
.empty-s.big { height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; gap: 12px; }

.stage { position: relative; padding: 0; }
.frame { width: 100%; height: 100%; border: 0; background: #fff; }
.frame.doc { background: #FBF6F2; }
.console { position: absolute; inset: 0; background: #20140f; display: flex; flex-direction: column; }
.console-h { display: flex; align-items: center; gap: 9px; padding: 12px 18px; color: #e6d3c8; font-size: 12.5px; border-bottom: 1px solid rgba(255,255,255,.08); }
.console-h .dot { width: 9px; height: 9px; border-radius: 50%; background: #F2997F; animation: pulse 1.3s infinite; }
.console-h .cnt2 { margin-left: auto; color: #9a8278; }
@keyframes pulse { 0% { box-shadow: 0 0 0 0 rgba(242,153,127,.5); } 70% { box-shadow: 0 0 0 8px rgba(242,153,127,0); } 100% { box-shadow: 0 0 0 0 rgba(242,153,127,0); } }
.console-body { flex: 1; overflow-y: auto; margin: 0; padding: 16px 20px; color: #d8c4b8; font-family: ui-monospace, "Cascadia Code", monospace; font-size: 12px; line-height: 1.65; white-space: pre-wrap; word-break: break-word; }
.row-end { display: flex; justify-content: flex-end; gap: 10px; }
</style>
