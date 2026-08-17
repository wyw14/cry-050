<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listAudit, listProfiles } from '@/api/services'

const profiles = ref<unknown[]>([])
const audits = ref<unknown[]>([])
const message = ref('')

async function refresh() {
  try {
    const [p, a] = await Promise.all([listProfiles({ per_page: 100 }), listAudit({ per_page: 100 })])
    profiles.value = p.data
    audits.value = a.data
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">设备档案</h1>
    <div v-if="message" class="message error">{{ message }}</div>
    <div class="card">
      <h3>设备档案列表</h3>
      <table v-if="profiles.length">
        <thead><tr><th>设备 ID</th><th>厂商</th><th>型号</th><th>购买价</th><th>保修至</th></tr></thead>
        <tbody>
          <tr v-for="(p, idx) in profiles" :key="idx">
            <td>{{ (p as any).equipment_id }}</td>
            <td>{{ (p as any).manufacturer }}</td>
            <td>{{ (p as any).model_number }}</td>
            <td>{{ (p as any).purchase_price }} {{ (p as any).currency }}</td>
            <td>{{ (p as any).warranty_expiry }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无设备档案。请通过 /equipment/{id}/profile 上传。</p>
    </div>

    <div class="card">
      <h3>审计日志（最近 100 条）</h3>
      <table v-if="audits.length">
        <thead><tr><th>时间</th><th>操作人</th><th>动作</th><th>资源</th><th>资源 ID</th></tr></thead>
        <tbody>
          <tr v-for="(a, idx) in audits" :key="idx">
            <td>{{ (a as any).occurred_at }}</td>
            <td>{{ (a as any).actor_name }}</td>
            <td>{{ (a as any).action }}</td>
            <td>{{ (a as any).resource }}</td>
            <td>{{ (a as any).resource_id }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无审计日志</p>
    </div>
  </div>
</template>
