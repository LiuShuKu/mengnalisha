<script setup>
import { ref, computed, onMounted } from 'vue'
import { useMessage } from 'naive-ui'
import { TrashOutline, TimeOutline, DocumentTextOutline } from '@vicons/ionicons5'
import { ListProjects, ListOutputs, GetOutput, DeleteOutput } from '../../wailsjs/go/main/App'

const message = useMessage()
const projects = ref([])
const pid = ref(null)
const list = ref([])
const current = ref(null)
const tab = ref('result')

const modeLabel = { result: '结果+总结', skills: '项目Skills', devdoc: '开发文档', designdoc: '设计文档' }
const isResultMode = computed(() => (current.value?.mode || 'result') === 'result')

async function reload() {
  projects.value = (await ListProjects()) || []
  if (!projects.value.length) { pid.value = null; list.value = []; return }
  const saved = Number(localStorage.getItem('pid'))
  if (!projects.value.find(p => p.id === pid.value)) pid.value = projects.value.find(p => p.id === saved) ? saved : projects.value[0].id
  await loadList()
}
async function loadList() {
  if (pid.value == null) { list.value = []; return }
  list.value = (await ListOutputs(pid.value)) || []
  if (list.value.length) open(list.value[0].id)
  else current.value = null
}
async function open(id) {
  try { current.value = await GetOutput(id); tab.value = 'result' } catch (e) { message.error('打开失败：' + e) }
}
async function del(id) {
  try { await DeleteOutput(id); if (current.value?.id === id) current.value = null; await loadList(); message.success('已删除') }
  catch (e) { message.error('删除失败：' + e) }
}

onMounted(reload)
defineExpose({ reload })
</script>

<template>
  <div class="hs">
    <div class="hs-list">
      <div class="hs-h">
        <h1>输出历史</h1>
        <n-select v-model:value="pid" :options="projects.map(p => ({ label: p.name, value: p.id }))"
          size="small" style="width: 140px" @update:value="loadList" />
      </div>
      <div v-if="!list.length" class="hs-empty"><n-icon :component="TimeOutline" size="34" /><p>该项目还没有输出。<br>去工作台生成一次会自动归档。</p></div>
      <div v-else class="hs-items">
        <div v-for="it in list" :key="it.id" class="hs-item" :class="{ on: current?.id === it.id }" @click="open(it.id)">
          <div class="hi-main">
            <strong>{{ it.title || '未命名' }}</strong>
            <span class="hi-sub">{{ modeLabel[it.mode] || it.mode }} · {{ it.createdAt }}</span>
          </div>
          <n-popconfirm @positive-click="del(it.id)" positive-text="删除" negative-text="取消">
            <template #trigger><button class="hi-del" @click.stop><n-icon :component="TrashOutline" size="15" /></button></template>
            确认删除？
          </n-popconfirm>
        </div>
      </div>
    </div>

    <div class="hs-detail">
      <div v-if="!current" class="hs-empty big"><n-icon :component="TimeOutline" size="46" /><p>选择左侧一条查看</p></div>
      <template v-else>
        <div class="hd-bar">
          <template v-if="isResultMode">
            <n-tabs v-model:value="tab" type="segment" size="small" style="max-width:230px">
              <n-tab name="result">结果.html</n-tab>
              <n-tab name="summary">总结.html</n-tab>
            </n-tabs>
          </template>
          <span v-else class="doc-name"><n-icon :component="DocumentTextOutline" size="14" />{{ modeLabel[current.mode] }}.html</span>
          <span class="hd-title">{{ current.title }} · {{ current.createdAt }}</span>
        </div>
        <div class="hd-stage">
          <iframe v-if="isResultMode" v-show="tab === 'result'" class="frame" :srcdoc="current.resultHTML"></iframe>
          <iframe v-if="isResultMode" v-show="tab === 'summary'" class="frame doc" :srcdoc="current.summaryHTML"></iframe>
          <iframe v-if="!isResultMode" class="frame doc" :srcdoc="current.resultHTML"></iframe>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.hs { display: flex; height: 100%; }
.hs-list { width: 300px; flex: 0 0 300px; height: 100%; overflow-y: auto; padding: 22px 16px; border-right: 1px solid rgba(180,150,135,.18); }
.hs-h { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; }
.hs-h h1 { font-size: 19px; }
.hs-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; color: #b3a097; text-align: center; padding: 50px 10px; }
.hs-empty p { font-size: 13px; line-height: 1.7; }
.hs-empty.big { height: 100%; }
.hs-items { display: flex; flex-direction: column; gap: 8px; }
.hs-item { display: flex; align-items: center; gap: 8px; background: #fff; border: 1px solid rgba(180,150,135,.2); border-radius: 14px; padding: 11px 13px; cursor: pointer; transition: .14s; }
.hs-item:hover { border-color: rgba(236,138,115,.45); }
.hs-item.on { background: rgba(236,138,115,.1); border-color: rgba(236,138,115,.5); }
.hi-main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }
.hi-main strong { font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.hi-sub { font-size: 11.5px; color: #a9968c; }
.hi-del { border: 0; background: transparent; color: #b3a097; cursor: pointer; padding: 5px; border-radius: 6px; display: grid; }
.hi-del:hover { background: rgba(233,51,35,.12); color: #E93323; }
.hs-detail { flex: 1; height: 100%; display: flex; flex-direction: column; background: rgba(180,150,135,.05); }
.hd-bar { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 18px; border-bottom: 1px solid rgba(180,150,135,.18); }
.doc-name { display: inline-flex; align-items: center; gap: 5px; font-size: 13px; color: #8a766c; }
.hd-title { font-size: 11.5px; color: #a9968c; white-space: nowrap; }
.hd-stage { flex: 1; position: relative; overflow: hidden; }
.frame { width: 100%; height: 100%; border: 0; background: #fff; }
.frame.doc { background: #FBF6F2; }
</style>
