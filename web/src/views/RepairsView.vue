<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  addRepairPart,
  addRepairStep,
  listRepairs,
  startRepairForIncident
} from '@/api/services'
import type { Repair } from '@/types'

const repairs = ref<Repair[]>([])
const message = ref('')
const incidentId = ref('')
const stepForm = ref<{ [id: string]: { description: string; duration: string } }>({})
const partForm = ref<{ [id: string]: { part_name: string; quantity: string; unit_price: string } }>({})

async function refresh() {
  const r = await listRepairs({ per_page: 100 })
  repairs.value = r.data
  for (const rp of repairs.value) {
    stepForm.value[rp.id] = { description: '', duration: '0' }
    partForm.value[rp.id] = { part_name: '', quantity: '1', unit_price: '0' }
  }
}

async function startNew() {
  message.value = ''
  try {
    await startRepairForIncident(incidentId.value)
    await refresh()
    message.value = '维修已开始'
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

async function addStep(id: string) {
  message.value = ''
  try {
    const f = stepForm.value[id]
    await addRepairStep(id, { description: f.description, duration: Number(f.duration) })
    await refresh()
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

async function addPart(id: string) {
  message.value = ''
  try {
    const f = partForm.value[id]
    await addRepairPart(id, { part_name: f.part_name, quantity: Number(f.quantity), unit_price: Number(f.unit_price) })
    await refresh()
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">维护协作</h1>
    <div v-if="message" class="message" :class="message.includes('成功') ? 'success' : 'error'">{{ message }}</div>
    <div class="card">
      <h3>为异常启动维修</h3>
      <label>异常 ID</label>
      <input v-model="incidentId" placeholder="incident id" />
      <button class="btn" @click="startNew" style="margin-top: 0.5rem;">启动维修</button>
    </div>

    <div class="card" v-for="rp in repairs" :key="rp.id">
      <h3>维修 {{ rp.id }}</h3>
      <p><strong>状态：</strong> {{ rp.status }} | <strong>开始：</strong> {{ rp.started_at }}</p>

      <h4>处理步骤</h4>
      <ul v-if="rp.steps.length">
        <li v-for="s in rp.steps" :key="s.id">#{{ s.order_index }} {{ s.description }} — {{ s.operator_name }} ({{ s.performed_at }})</li>
      </ul>
      <p v-else>无</p>
      <div class="row" v-if="rp.status === 'in_progress'">
        <input v-model="stepForm[rp.id].description" placeholder="步骤描述" style="flex: 2;" />
        <input v-model="stepForm[rp.id].duration" placeholder="耗时(纳秒)" style="flex: 1;" />
        <button class="btn" @click="addStep(rp.id)">+ 步骤</button>
      </div>

      <h4>备件消耗</h4>
      <ul v-if="rp.parts.length">
        <li v-for="p in rp.parts" :key="p.id">{{ p.part_name }} × {{ p.quantity }} @ {{ p.unit_price }} {{ p.currency }}</li>
      </ul>
      <p v-else>无</p>
      <div class="row" v-if="rp.status === 'in_progress'">
        <input v-model="partForm[rp.id].part_name" placeholder="备件名" style="flex: 2;" />
        <input v-model="partForm[rp.id].quantity" placeholder="数量" style="flex: 1;" />
        <input v-model="partForm[rp.id].unit_price" placeholder="单价" style="flex: 1;" />
        <button class="btn" @click="addPart(rp.id)">+ 备件</button>
      </div>
    </div>
  </div>
</template>
