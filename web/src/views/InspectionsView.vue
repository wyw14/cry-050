<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  createInspectionTask,
  createTemplate,
  listEquipment,
  listInspectionTasks,
  listTemplates,
  startInspectionTask,
  submitInspectionResult
} from '@/api/services'
import type { Equipment, InspectionTask, InspectionTemplate } from '@/types'

const equipment = ref<Equipment[]>([])
const templates = ref<InspectionTemplate[]>([])
const tasks = ref<InspectionTask[]>([])
const message = ref('')

const tplForm = ref({ name: '', items: '外观检查\n电源指示灯\n温度读数' })

const taskForm = ref({
  equipment_id: '',
  template_id: '',
  scheduled_at: new Date().toISOString(),
  due_at: new Date(Date.now() + 3600_000).toISOString(),
  assignee_id: 'demo-user'
})

const resultForm = ref({ notes: '', values: 'temperature=20' })

async function refresh() {
  const [e, t, tk] = await Promise.all([
    listEquipment({ per_page: 100 }),
    listTemplates(),
    listInspectionTasks({ per_page: 100 })
  ])
  equipment.value = e.data
  templates.value = t.data
  tasks.value = tk.data
}

async function submitTpl() {
  message.value = ''
  try {
    const items = tplForm.value.items.split('\n').filter(Boolean).map((name) => ({ name, required: false }))
    await createTemplate({ name: tplForm.value.name, items })
    await refresh()
    message.value = '模板已创建'
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

async function submitTask() {
  message.value = ''
  try {
    await createInspectionTask({ ...taskForm.value })
    await refresh()
    message.value = '巡检任务已创建'
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

async function start(id: string) {
  await startInspectionTask(id)
  await refresh()
}

async function submitResult(id: string) {
  message.value = ''
  try {
    const values: Record<string, number> = {}
    for (const kv of resultForm.value.values.split(/\s+/)) {
      const [k, v] = kv.split('=')
      if (k && v) values[k] = Number(v)
    }
    await submitInspectionResult(id, { values, notes: resultForm.value.notes })
    message.value = '巡检结果已提交'
    await refresh()
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">巡检执行</h1>
    <div v-if="message" class="message" :class="message.includes('已') ? 'success' : 'error'">{{ message }}</div>
    <div class="card">
      <h3>巡检模板</h3>
      <label>模板名称</label>
      <input v-model="tplForm.name" placeholder="如：通用安全巡检表" />
      <label>检查项（每行一项）</label>
      <textarea v-model="tplForm.items" rows="4"></textarea>
      <button class="btn" @click="submitTpl" style="margin-top: 1rem;">创建模板</button>
    </div>

    <div class="card">
      <h3>创建巡检任务</h3>
      <label>设备</label>
      <select v-model="taskForm.equipment_id">
        <option value="">请选择</option>
        <option v-for="e in equipment" :key="e.id" :value="e.id">{{ e.name }}</option>
      </select>
      <label>模板</label>
      <select v-model="taskForm.template_id">
        <option value="">请选择</option>
        <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
      </select>
      <label>计划时间</label>
      <input v-model="taskForm.scheduled_at" />
      <label>截止时间</label>
      <input v-model="taskForm.due_at" />
      <button class="btn" @click="submitTask" style="margin-top: 1rem;">创建任务</button>
    </div>

    <div class="card">
      <h3>巡检任务列表</h3>
      <table v-if="tasks.length">
        <thead><tr><th>设备</th><th>计划时间</th><th>截止</th><th>状态</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="t in tasks" :key="t.id">
            <td>{{ equipment.find((e) => e.id === t.equipment_id)?.name ?? t.equipment_id }}</td>
            <td>{{ t.scheduled_at }}</td>
            <td>{{ t.due_at }}</td>
            <td><span class="status-badge" :class="`status-${t.status}`">{{ t.status }}</span></td>
            <td>
              <button v-if="t.status === 'pending'" class="btn" @click="start(t.id)">开始</button>
              <template v-if="t.status === 'in_progress'">
                <input v-model="resultForm.values" placeholder="key=value 逗号分隔" style="margin: 0.5rem 0; width: 200px;" />
                <input v-model="resultForm.notes" placeholder="备注" style="margin: 0.5rem 0; width: 200px;" />
                <button class="btn success" @click="submitResult(t.id)">提交结果</button>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无巡检任务</p>
    </div>
  </div>
</template>
