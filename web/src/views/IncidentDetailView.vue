<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  completeRepair,
  confirmIncident,
  forceIsolate,
  getIncident,
  getTimeline,
  recoverIncident,
  scrapIncident,
  startRepair
} from '@/api/services'
import type { Incident, TimelineEntry } from '@/types'

const route = useRoute()
const id = String(route.params.id)
const incident = ref<Incident | null>(null)
const timeline = ref<TimelineEntry[]>([])
const message = ref('')

async function refresh() {
  incident.value = await getIncident(id)
  const tl = await getTimeline(id)
  timeline.value = tl
}

async function action(fn: () => Promise<Incident>, label: string) {
  message.value = ''
  try {
    await fn()
    await refresh()
    message.value = `${label} 成功`
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">异常详情</h1>
    <div v-if="message" class="message" :class="message.endsWith('成功') ? 'success' : 'error'">{{ message }}</div>
    <div v-if="incident" class="card">
      <h3>{{ incident.title }}</h3>
      <p><strong>状态：</strong> <span class="status-badge" :class="`status-${incident.status}`">{{ incident.status }}</span></p>
      <p><strong>类别：</strong> {{ incident.category }}</p>
      <p><strong>风险：</strong> {{ incident.risk_level }}</p>
      <p><strong>描述：</strong> {{ incident.description }}</p>
      <p><strong>上报时间：</strong> {{ incident.reported_at }}</p>
      <div class="row" style="margin-top: 1rem;">
        <button v-if="incident.status === 'pending_confirmation'" class="btn warning" @click="action(() => confirmIncident(id), '确认')">确认</button>
        <button v-if="incident.status === 'pending_confirmation'" class="btn danger" @click="action(() => forceIsolate(id), '隔离')">强制隔离</button>
        <button v-if="incident.status === 'isolated' || incident.status === 'pending_confirmation'" class="btn" @click="action(() => startRepair(id), '开始维修')">开始维修</button>
        <button v-if="incident.status === 'repairing'" class="btn success" @click="action(() => completeRepair(id), '完成维修')">完成维修</button>
        <button v-if="incident.status === 'pending_reinspect'" class="btn success" @click="action(() => recoverIncident(id), '恢复')">恢复使用</button>
        <button v-if="incident.status !== 'recovered' && incident.status !== 'scrapped'" class="btn danger" @click="action(() => scrapIncident(id), '报废')">报废</button>
      </div>
    </div>

    <div class="card">
      <h3>事件时间线</h3>
      <ul v-if="timeline.length">
        <li v-for="t in timeline" :key="t.id">
          <strong>{{ t.occurred_at }}</strong> — {{ t.event_type }}: {{ t.summary }} <em v-if="t.actor_name">({{ t.actor_name }})</em>
        </li>
      </ul>
      <p v-else>暂无时间线</p>
    </div>
  </div>
</template>
