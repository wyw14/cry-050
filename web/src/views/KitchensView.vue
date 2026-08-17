<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { createKitchen, listKitchens } from '@/api/services'
import type { Kitchen } from '@/types'

const kitchens = ref<Kitchen[]>([])
const form = ref({ name: '', address: '', manager_name: '' })
const message = ref('')

async function refresh() {
  const r = await listKitchens({ per_page: 100 })
  kitchens.value = r.data
}

async function submit() {
  message.value = ''
  try {
    await createKitchen(form.value)
    form.value = { name: '', address: '', manager_name: '' }
    await refresh()
    message.value = '厨房已创建'
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">厨房管理</h1>
    <div v-if="message" class="message success">{{ message }}</div>
    <div class="card">
      <h3>新建厨房</h3>
      <label>名称</label>
      <input v-model="form.name" placeholder="如：阳光社区共享厨房" />
      <label>地址</label>
      <input v-model="form.address" placeholder="详细地址" />
      <label>负责人</label>
      <input v-model="form.manager_name" placeholder="负责人姓名" />
      <button class="btn" @click="submit" style="margin-top: 1rem;">创建</button>
    </div>
    <div class="card">
      <h3>厨房列表</h3>
      <table v-if="kitchens.length">
        <thead><tr><th>名称</th><th>地址</th><th>负责人</th><th>创建时间</th></tr></thead>
        <tbody>
          <tr v-for="k in kitchens" :key="k.id">
            <td>{{ k.name }}</td>
            <td>{{ k.address }}</td>
            <td>{{ k.manager_name }}</td>
            <td>{{ k.created_at }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无厨房</p>
    </div>
  </div>
</template>
