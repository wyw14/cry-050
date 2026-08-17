<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { acknowledgeAlert, listAlerts, resolveAlert } from '@/api/services'
import type { Alert } from '@/types'

const alerts = ref<Alert[]>([])
const message = ref('')

async function refresh() {
  const r = await listAlerts({ per_page: 100 })
  alerts.value = r.data
}

async function ack(id: string) {
  try {
    await acknowledgeAlert(id)
    await refresh()
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

async function resolve(id: string) {
  try {
    await resolveAlert(id)
    await refresh()
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">风险中心</h1>
    <div v-if="message" class="message error">{{ message }}</div>
    <div class="card">
      <h3>告警列表</h3>
      <table v-if="alerts.length">
        <thead><tr><th>类型</th><th>严重级别</th><th>消息</th><th>状态</th><th>时间</th><th>操作</th></tr></thead>
        <tbody>
          <tr v-for="a in alerts" :key="a.id">
            <td>{{ a.type }}</td>
            <td>{{ a.severity }}</td>
            <td>{{ a.message }}</td>
            <td>{{ a.status }}</td>
            <td>{{ a.created_at }}</td>
            <td>
              <button v-if="a.status === 'open'" class="btn warning" @click="ack(a.id)">确认</button>
              <button v-if="a.status !== 'resolved'" class="btn success" @click="resolve(a.id)">解决</button>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无告警</p>
    </div>
  </div>
</template>
