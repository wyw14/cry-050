<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { addRecoveryEvidence, listInbox } from '@/api/services'

const incidentId = ref('')
const notes = ref('')
const photoPath = ref('')
const inbox = ref<unknown[]>([])
const message = ref('')

async function refresh() {
  try {
    inbox.value = await listInbox()
  } catch {
    inbox.value = []
  }
}

async function submit() {
  message.value = ''
  try {
    await addRecoveryEvidence({ incident_id: incidentId.value, notes: notes.value, photo_path: photoPath.value })
    message.value = '复检证据已上传'
    notes.value = ''
    photoPath.value = ''
  } catch (e: unknown) {
    message.value = (e as Error).message
  }
}

onMounted(refresh)
</script>

<template>
  <div class="container">
    <h1 class="page-title">复检</h1>
    <div v-if="message" class="message" :class="message.includes('已上传') ? 'success' : 'error'">{{ message }}</div>
    <div class="card">
      <h3>上传复检证据</h3>
      <label>异常 ID</label>
      <input v-model="incidentId" />
      <label>复检结论</label>
      <textarea v-model="notes" rows="3"></textarea>
      <label>照片路径（可选）</label>
      <input v-model="photoPath" />
      <button class="btn" @click="submit" style="margin-top: 1rem;">提交证据</button>
    </div>

    <div class="card">
      <h3>本地通知收件箱</h3>
      <table v-if="inbox.length">
        <thead><tr><th>收件人</th><th>主题</th><th>状态</th><th>时间</th></tr></thead>
        <tbody>
          <tr v-for="(n, idx) in inbox" :key="idx">
            <td>{{ (n as any).recipient }}</td>
            <td>{{ (n as any).subject }}</td>
            <td>{{ (n as any).status }}</td>
            <td>{{ (n as any).sent_at }}</td>
          </tr>
        </tbody>
      </table>
      <p v-else>暂无通知</p>
    </div>
  </div>
</template>
