<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createEquipment, createIncident, createKitchen, listEquipment, listIncidents, listKitchens } from '@/api/services'
import type { Equipment, Incident, Kitchen } from '@/types'

const kitchens = ref<Kitchen[]>([])
const equipment = ref<Equipment[]>([])
const incidents = ref<Incident[]>([])
const message = ref('')
const form = ref({
  equipment_id: '',
  category: 'other',
  risk_level: 'medium',
  title: '',
  description: '',
  idempotency_key: ''
})

async function refresh() {
  const [k, e, i] = await Promise.all([
    listKitchens({ per_page: 100 }),
    listEquipment({ per_page: 100 }),
    listIncidents({ per_page: 100 })
  ])
  kitchens.value = k.data
  equipment.value = e.data
  incidents.value = i.data
}

async function submit() {
  message.value = ''
  if (!form.value.idempotency_key) {
    form.value.idempotency_key = `web-${Date.now()}`
  }
  try {
    await createIncident({
      equipment_id: form.value.equipment_id,
      category: form.value.category,
      risk_level: form.value.risk_level,
      title: form.value.title,
      description: form.value.description,
      occurred_at: new Date().toISOString(),
      idempotency_key: form.value.idempotency_key
    })
    form.value = {
      equipment_id: '',
      category: 'other',
      risk_level: 'medium',
      title: '',
      description: '',
      idempotency_key: ''
    }
    await refresh()
    message.value = '异常已上报'
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(async () => {
  try {
    await refresh()
    if (kitchens.value.length === 0) {
      // Auto-create demo kitchen + equipment for ease of use.
      const k = await createKitchen({ name: '阳光社区共享厨房', address: '上海市浦东新区', manager_name: '李芳' })
      await createEquipment({ kitchen_id: k.id, name: '高温烤箱#1', type: 'oven', risk_level: 'high', location: '烘焙区' })
      await createEquipment({ kitchen_id: k.id, name: '四门冰柜#1', type: 'freezer', risk_level: 'medium', location: '冷藏区' })
      await refresh()
    }
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
})
</script>

<template>
  <div class="container">
    <h1 class="page-title">异常上报</h1>
    <div v-if="message" class="message" :class="message.includes('已上报') ? 'success' : 'error'">{{ message }}</div>
    <div class="card">
      <h3>新建异常</h3>
      <label>设备</label>
      <select v-model="form.equipment_id">
        <option value="">请选择设备</option>
        <option v-for="e in equipment" :key="e.id" :value="e.id">{{ e.name }}（{{ e.type }}）</option>
      </select>
      <label>标题</label>
      <input v-model="form.title" placeholder="一句话描述异常" />
      <label>故障分类</label>
      <select v-model="form.category">
        <option value="gas">燃气</option>
        <option value="high_temp">高温</option>
        <option value="smoke">排烟</option>
        <option value="refrigeration">制冷</option>
        <option value="electrical">电气</option>
        <option value="other">其他</option>
      </select>
      <label>风险等级</label>
      <select v-model="form.risk_level">
        <option value="low">低</option>
        <option value="medium">中</option>
        <option value="high">高</option>
        <option value="none">无</option>
      </select>
      <label>详细描述</label>
      <textarea v-model="form.description" rows="3" placeholder="补充信息"></textarea>
      <label>幂等键（可留空自动生成）</label>
      <input v-model="form.idempotency_key" placeholder="重试时使用同一键避免重复上报" />
      <button class="btn" @click="submit" style="margin-top: 1rem;">上报</button>
    </div>

    <div class="card">
      <h3>异常列表</h3>
      <table v-if="incidents.length">
        <thead>
          <tr><th>标题</th><th>设备</th><th>类别</th><th>风险</th><th>状态</th><th>上报时间</th></tr>
        </thead>
        <tbody>
          <tr v-for="i in incidents" :key="i.id">
            <td>
              <router-link :to="`/incidents/${i.id}`">{{ i.title }}</router-link>
            </td>
            <td>{{ equipment.find((e) => e.id === i.equipment_id)?.name ?? i.equipment_id }}</td>
            <td>{{ i.category }}</td>
            <td>{{ i.risk_level }}</td>
            <td><span class="status-badge" :class="`status-${i.status}`">{{ i.status }}</span></td>
            <td>{{ i.reported_at }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无异常</p>
    </div>
  </div>
</template>
