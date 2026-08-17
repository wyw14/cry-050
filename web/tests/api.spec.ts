import { describe, it, expect, vi, beforeEach } from 'vitest'
import * as services from '@/api/services'

// Mock the axios client so tests don't need a live server.
vi.mock('@/api/client', () => {
  const fakeClient = {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn()
  }
  return { apiClient: fakeClient }
})

import { apiClient } from '@/api/client'

describe('services', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('listKitchens passes params through', async () => {
    ;(apiClient.get as any).mockResolvedValue({
      data: { data: [], pagination: { page: 1, per_page: 10, total: 0, total_pages: 0 } }
    })
    const r = await services.listKitchens({ per_page: 10 })
    expect(apiClient.get).toHaveBeenCalledWith('/kitchens', { params: { per_page: 10 } })
    expect(r.data).toEqual([])
  })

  it('createIncident posts to /incidents', async () => {
    ;(apiClient.post as any).mockResolvedValue({ data: { id: 'inc-1' } })
    const r = await services.createIncident({
      equipment_id: 'eq-1',
      category: 'gas',
      title: 'leak',
      idempotency_key: 'k-1'
    })
    expect(apiClient.post).toHaveBeenCalledWith('/incidents', expect.objectContaining({ equipment_id: 'eq-1' }))
    expect(r.id).toBe('inc-1')
  })

  it('listAlerts returns paginated data', async () => {
    ;(apiClient.get as any).mockResolvedValue({
      data: { data: [{ id: 'a1', type: 'high_risk' }], pagination: { page: 1, per_page: 100, total: 1, total_pages: 1 } }
    })
    const r = await services.listAlerts()
    expect(r.data).toHaveLength(1)
  })
})
