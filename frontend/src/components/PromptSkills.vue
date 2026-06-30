<script setup>
import { ref, onMounted } from 'vue'
import { useMessage, useDialog } from 'naive-ui'
import {
  AddOutline, CreateOutline, TrashOutline, ArrowUpOutline, ArrowDownOutline, RefreshOutline,
} from '@vicons/ionicons5'
import {
  GetSystemPrompt, SetSystemPrompt, ListSkills, UpsertSkill,
  DeleteSkill, ReorderSkills, ResetPromptsAndSkills,
} from '../../wailsjs/go/main/App'

const message = useMessage()
const dialog = useDialog()

const systemPrompt = ref('')
const skills = ref([])
const savingPrompt = ref(false)

const showEdit = ref(false)
const form = ref({ id: 0, name: '', content: '', enabled: true })
const isNew = ref(true)

async function load() {
  try {
    systemPrompt.value = await GetSystemPrompt()
    skills.value = (await ListSkills()) || []
  } catch (e) { message.error('读取失败：' + e) }
}
onMounted(load)

async function savePrompt() {
  savingPrompt.value = true
  try { await SetSystemPrompt(systemPrompt.value); message.success('基础提示词已保存') }
  catch (e) { message.error('保存失败：' + e) }
  finally { savingPrompt.value = false }
}

async function toggle(sk) {
  try { await UpsertSkill({ ...sk }); }
  catch (e) { message.error('保存失败：' + e); load() }
}

async function move(i, dir) {
  const j = i + dir
  if (j < 0 || j >= skills.value.length) return
  const arr = skills.value.slice()
  ;[arr[i], arr[j]] = [arr[j], arr[i]]
  skills.value = arr
  try { await ReorderSkills(arr.map(s => s.id)) }
  catch (e) { message.error('排序失败：' + e); load() }
}

function openAdd() {
  isNew.value = true
  form.value = { id: 0, name: '', content: '', enabled: true }
  showEdit.value = true
}
function openEdit(sk) {
  isNew.value = false
  form.value = { ...sk }
  showEdit.value = true
}
async function saveSkill() {
  if (!form.value.name.trim() || !form.value.content.trim()) {
    message.warning('名称和内容都要填'); return
  }
  try {
    await UpsertSkill({ ...form.value })
    showEdit.value = false
    message.success(isNew.value ? '已添加 skill' : '已更新')
    await load()
  } catch (e) { message.error('保存失败：' + e) }
}
function delSkill(sk) {
  dialog.warning({
    title: '删除 skill', content: `确认删除「${sk.name}」？`,
    positiveText: '删除', negativeText: '取消',
    onPositiveClick: async () => {
      try { await DeleteSkill(sk.id); message.success('已删除'); await load() }
      catch (e) { message.error('删除失败：' + e) }
    },
  })
}
function resetAll() {
  dialog.warning({
    title: '还原默认', content: '会清空你对系统提示词和 skills 的改动，恢复内置默认。继续？',
    positiveText: '还原', negativeText: '取消',
    onPositiveClick: async () => {
      try { await ResetPromptsAndSkills(); message.success('已还原'); await load() }
      catch (e) { message.error('还原失败：' + e) }
    },
  })
}
</script>

<template>
  <div class="ps">
    <n-card title="基础系统提示词" class="card" :bordered="false">
      <template #header-extra>
        <n-button size="tiny" tertiary @click="resetAll">
          <template #icon><n-icon :component="RefreshOutline" /></template>还原默认
        </n-button>
      </template>
      <p class="desc">每次生成时，发给模型的系统提示词 = 这段基础提示词 + 下方<b>启用</b>的 Skills（按顺序拼接）。输出三段格式固定在内部，无需你管。</p>
      <n-input v-model:value="systemPrompt" type="textarea" :autosize="{ minRows: 6, maxRows: 14 }" class="mono" />
      <div class="row-end">
        <n-button type="primary" size="small" :loading="savingPrompt" @click="savePrompt">保存基础提示词</n-button>
      </div>
    </n-card>

    <n-card title="Skills（能力模块 · 执行顺序自上而下）" class="card" :bordered="false">
      <template #header-extra>
        <n-button size="tiny" type="primary" @click="openAdd">
          <template #icon><n-icon :component="AddOutline" /></template>添加 Skill
        </n-button>
      </template>

      <div v-if="!skills.length" class="empty">还没有 skills</div>

      <div v-else class="sk-list">
        <div v-for="(sk, i) in skills" :key="sk.id" class="sk" :class="{ off: !sk.enabled }">
          <div class="ord">
            <button class="ic" :disabled="i === 0" @click="move(i, -1)"><n-icon :component="ArrowUpOutline" size="14" /></button>
            <span class="num">{{ i + 1 }}</span>
            <button class="ic" :disabled="i === skills.length - 1" @click="move(i, 1)"><n-icon :component="ArrowDownOutline" size="14" /></button>
          </div>
          <div class="body">
            <div class="top">
              <strong>{{ sk.name }}</strong>
              <span v-if="sk.builtin" class="tag">内置</span>
            </div>
            <p class="content">{{ sk.content }}</p>
          </div>
          <div class="ops">
            <n-switch :value="sk.enabled" size="small" @update:value="(v) => { sk.enabled = v; toggle(sk) }" />
            <button class="ic" @click="openEdit(sk)"><n-icon :component="CreateOutline" size="15" /></button>
            <button class="ic danger" @click="delSkill(sk)"><n-icon :component="TrashOutline" size="15" /></button>
          </div>
        </div>
      </div>
    </n-card>

    <n-modal v-model:show="showEdit" preset="card" :title="isNew ? '添加 Skill' : '编辑 Skill'" style="width: 580px;">
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="名称">
          <n-input v-model:value="form.name" placeholder="如：表单校验规范 / 某客户专属偏好" />
        </n-form-item>
        <n-form-item label="内容（提示词片段）">
          <n-input v-model:value="form.content" type="textarea" :autosize="{ minRows: 5, maxRows: 12 }" placeholder="写给模型的约束/指引…" />
        </n-form-item>
        <n-form-item label="启用">
          <n-switch v-model:value="form.enabled" />
        </n-form-item>
      </n-form>
      <template #footer>
        <div class="row-end">
          <n-button @click="showEdit = false">取消</n-button>
          <n-button type="primary" @click="saveSkill">保存</n-button>
        </div>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.ps { display: flex; flex-direction: column; gap: 16px; }
.card { box-shadow: 0 4px 22px rgba(0,0,0,.06); border-radius: 14px; }
.desc { font-size: 12.5px; color: #8a90a0; margin-bottom: 12px; line-height: 1.7; }
.desc b { color: #CC6A52; }
.mono :deep(textarea) { font-family: ui-monospace, "Cascadia Code", monospace; font-size: 12.5px; line-height: 1.7; }
.row-end { display: flex; justify-content: flex-end; gap: 10px; margin-top: 12px; }
.empty { color: #8a90a0; font-size: 13px; padding: 14px; text-align: center; }
.sk-list { display: flex; flex-direction: column; gap: 10px; }
.sk { display: flex; gap: 12px; align-items: stretch; background: rgba(128,128,128,.05); border: 1px solid rgba(128,128,128,.13); border-radius: 15px; padding: 12px 14px; transition: .14s; }
.sk.off { opacity: .5; }
.ord { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px; flex: 0 0 auto; }
.ord .num { font-size: 11px; color: #8a90a0; }
.body { flex: 1; min-width: 0; }
.top { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.top strong { font-size: 13.5px; }
.tag { font-size: 10px; padding: 1px 7px; border-radius: 6px; background: rgba(236,138,115,.15); color: #CC6A52; }
.content { font-size: 12px; color: #8a90a0; line-height: 1.6; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.ops { display: flex; align-items: center; gap: 8px; flex: 0 0 auto; }
.ic { border: 0; background: transparent; color: #9aa0ad; cursor: pointer; padding: 5px; border-radius: 6px; display: grid; place-items: center; }
.ic:hover:not(:disabled) { background: rgba(236,138,115,.14); color: #CC6A52; }
.ic:disabled { opacity: .3; cursor: not-allowed; }
.ic.danger:hover { background: rgba(233,51,35,.12); color: #E93323; }
</style>
