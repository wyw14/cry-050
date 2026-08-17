<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useOverviewStore } from '@/stores/incidents'

const store = useOverviewStore()

onMounted(() => store.refresh())

const stats = computed(() => {
  const totalEq = store.equipment.length
  const isolated = store.equipment.filter((e) => e.status === 'isolated').length
  const repairing = store.equipment.filter((e) => e.status === 'repairing').length
  const openIncidents = store.incidents.filter((i) => i.status !== 'recovered' && i.status !== 'scrapped').length
  return { totalEq, isolated, repairing, openIncidents }
})
</script>

<template>
  <div class="container">
    <h1 class="page-title">厨房总览</h1>
    <div v-if="store.error" class="message error">{{ store.error }}</div>
    <div class="row">
      <div class="card column">
        <h3>厨房数</h3>
        <p style="font-size: 2rem; margin: 0;">{{ store.kitchens.length }}</p>
      </div>
      <div class="card column">
        <h3>设备总数</h3>
        <p style="font-size: 2rem; margin: 0;">{{ stats.totalEq }}</p>
      </div>
      <div class="card column">
        <h3>已隔离</h3>
        <p style="font-size: 2rem; margin: 0; color: var(--color-danger);">{{ stats.isolated }}</p>
      </div>
      <div class="card column">
        <h3>处理中</h3>
        <p style="font-size: 2rem; margin: 0; color: var(--color-warning);">{{ stats.repairing }}</p>
      </div>
      <div class="card column">
        <h3>未关闭异常</h3>
        <p style="font-size: 2rem; margin: 0; color: var(--color-primary);">{{ stats.openIncidents }}</p>
      </div>
    </div>

    <div class="card">
      <h3>厨房列表</h3>
      <table v-if="store.kitchens.length">
        <thead>
          <tr><th>名称</th><th>地址</th><th>负责人</th><th>设备数</th></tr>
        </thead>
        <tbody>
          <tr v-for="k in store.kitchens" :key="k.id">
            <td>{{ k.name }}</td>
            <td>{{ k.address }}</td>
            <td>{{ k.manager_name }}</td>
            <td>{{ store.equipment.filter((e) => e.kitchen_id === k.id).length }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无厨房数据，请先创建厨房。</p>
    </div>

    <div class="card">
      <h3>最近异常</h3>
      <table v-if="store.incidents.length">
        <thead>
          <tr><th>标题</th><th>类别</th><th>风险</th><th>状态</th><th>上报时间</th></tr>
        </thead>
        <tbody>
          <tr v-for="i in store.incidents.slice(0, 10)" :key="i.id">
            <td>
              <router-link :to="`/incidents/${i.id}`">{{ i.title }}</router-link>
            </td>
            <td>{{ i.category }}</td>
            <td>{{ i.risk_level }}</td>
            <td><span class="status-badge" :class="`status-${i.status}`">{{ i.status }}</span></td>
            <td>{{ i.reported_at }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无异常记录。</p>
    </div>
  </div>
</template>
