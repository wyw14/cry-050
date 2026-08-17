import { apiClient } from './client'
import type {
  Alert,
  Equipment,
  Incident,
  InspectionTask,
  InspectionTemplate,
  Kitchen,
  ListResponse,
  Repair,
  TimelineEntry
} from '@/types'

export async function listKitchens(params: Record<string, string | number> = {}): Promise<ListResponse<Kitchen>> {
  const r = await apiClient.get<ListResponse<Kitchen>>('/kitchens', { params })
  return r.data
}

export async function createKitchen(input: { name: string; address?: string; manager_name?: string }): Promise<Kitchen> {
  const r = await apiClient.post<Kitchen>('/kitchens', input)
  return r.data
}

export async function listEquipment(params: Record<string, string | number> = {}): Promise<ListResponse<Equipment>> {
  const r = await apiClient.get<ListResponse<Equipment>>('/equipment', { params })
  return r.data
}

export async function createEquipment(input: {
  kitchen_id: string
  name: string
  type: string
  risk_level?: string
  location?: string
}): Promise<Equipment> {
  const r = await apiClient.post<Equipment>('/equipment', input)
  return r.data
}

export async function listIncidents(params: Record<string, string | number> = {}): Promise<ListResponse<Incident>> {
  const r = await apiClient.get<ListResponse<Incident>>('/incidents', { params })
  return r.data
}

export async function getIncident(id: string): Promise<Incident> {
  const r = await apiClient.get<Incident>(`/incidents/${id}`)
  return r.data
}

export async function createIncident(input: {
  equipment_id: string
  category: string
  risk_level?: string
  title: string
  description?: string
  occurred_at?: string
  idempotency_key: string
}): Promise<Incident> {
  const r = await apiClient.post<Incident>('/incidents', input)
  return r.data
}

export async function confirmIncident(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/confirm`)
  return r.data
}

export async function forceIsolate(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/force_isolate`)
  return r.data
}

export async function startRepair(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/start_repair`)
  return r.data
}

export async function completeRepair(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/complete_repair`)
  return r.data
}

export async function recoverIncident(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/recover`)
  return r.data
}

export async function scrapIncident(id: string): Promise<Incident> {
  const r = await apiClient.post<Incident>(`/incidents/${id}/scrap`)
  return r.data
}

export async function getTimeline(id: string): Promise<TimelineEntry[]> {
  const r = await apiClient.get<{ data: TimelineEntry[] }>(`/incidents/${id}/timeline`)
  return r.data.data
}

export async function listRepairs(params: Record<string, string | number> = {}): Promise<ListResponse<Repair>> {
  const r = await apiClient.get<ListResponse<Repair>>('/repairs', { params })
  return r.data
}

export async function getRepair(id: string): Promise<Repair> {
  const r = await apiClient.get<Repair>(`/repairs/${id}`)
  return r.data
}

export async function startRepairForIncident(incident_id: string): Promise<Repair> {
  const r = await apiClient.post<Repair>('/repairs', { incident_id })
  return r.data
}

export async function addRepairStep(id: string, input: { description: string; duration?: number }): Promise<Repair> {
  const r = await apiClient.post<Repair>(`/repairs/${id}/steps`, input)
  return r.data
}

export async function addRepairPart(id: string, input: { part_name: string; quantity: number; unit_price?: number; currency?: string }): Promise<Repair> {
  const r = await apiClient.post<Repair>(`/repairs/${id}/parts`, input)
  return r.data
}

export async function listTemplates(): Promise<ListResponse<InspectionTemplate>> {
  const r = await apiClient.get<ListResponse<InspectionTemplate>>('/inspections/templates')
  return r.data
}

export async function createTemplate(input: { name: string; items: Array<{ name: string; required?: boolean }>; thresholds?: Array<{ name: string; min?: number; max?: number; unit?: string }> }): Promise<InspectionTemplate> {
  const r = await apiClient.post<InspectionTemplate>('/inspections/templates', input)
  return r.data
}

export async function listInspectionTasks(params: Record<string, string | number> = {}): Promise<ListResponse<InspectionTask>> {
  const r = await apiClient.get<ListResponse<InspectionTask>>('/inspections/tasks', { params })
  return r.data
}

export async function createInspectionTask(input: {
  equipment_id: string
  template_id: string
  scheduled_at: string
  due_at: string
  assignee_id?: string
}): Promise<InspectionTask> {
  const r = await apiClient.post<InspectionTask>('/inspections/tasks', input)
  return r.data
}

export async function startInspectionTask(id: string): Promise<InspectionTask> {
  const r = await apiClient.post<InspectionTask>(`/inspections/tasks/${id}/start`)
  return r.data
}

export async function submitInspectionResult(id: string, input: { values?: Record<string, number>; booleans?: Record<string, boolean>; notes?: string; thresholds?: Array<{ name: string; min?: number; max?: number; unit?: string }> }): Promise<unknown> {
  const r = await apiClient.post(`/inspections/tasks/${id}/result`, input)
  return r.data
}

export async function addRecoveryEvidence(input: { incident_id: string; notes?: string; photo_path?: string }): Promise<unknown> {
  const r = await apiClient.post('/recovery/evidence', input)
  return r.data
}

export async function listInbox(): Promise<unknown[]> {
  const r = await apiClient.get<{ data: unknown[] }>('/recovery/inbox')
  return r.data.data
}

export async function listAlerts(params: Record<string, string | number> = {}): Promise<ListResponse<Alert>> {
  const r = await apiClient.get<ListResponse<Alert>>('/alerts', { params })
  return r.data
}

export async function acknowledgeAlert(id: string): Promise<Alert> {
  const r = await apiClient.post<Alert>(`/alerts/${id}/ack`)
  return r.data
}

export async function resolveAlert(id: string): Promise<Alert> {
  const r = await apiClient.post<Alert>(`/alerts/${id}/resolve`)
  return r.data
}

export async function listProfiles(params: Record<string, string | number> = {}): Promise<ListResponse<unknown>> {
  const r = await apiClient.get<ListResponse<unknown>>('/audit/profiles', { params })
  return r.data
}

export async function listAudit(params: Record<string, string | number> = {}): Promise<ListResponse<unknown>> {
  const r = await apiClient.get<ListResponse<unknown>>('/audit', { params })
  return r.data
}
