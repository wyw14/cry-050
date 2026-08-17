import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as svc from '@/api/services'
import type { Incident, Kitchen, Equipment } from '@/types'

export const useOverviewStore = defineStore('overview', () => {
  const kitchens = ref<Kitchen[]>([])
  const equipment = ref<Equipment[]>([])
  const incidents = ref<Incident[]>([])
  const loading = ref(false)
  const error = ref('')

  async function refresh() {
    loading.value = true
    error.value = ''
    try {
      const [k, e, i] = await Promise.all([
        svc.listKitchens({ per_page: 100 }),
        svc.listEquipment({ per_page: 100 }),
        svc.listIncidents({ per_page: 100 })
      ])
      kitchens.value = k.data
      equipment.value = e.data
      incidents.value = i.data
    } catch (e: unknown) {
      error.value = (e as Error).message
    } finally {
      loading.value = false
    }
  }

  return { kitchens, equipment, incidents, loading, error, refresh }
})
