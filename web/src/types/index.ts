export type RiskLevel = 'low' | 'medium' | 'high' | 'none'

export type EquipmentType = 'oven' | 'freezer' | 'smoke_hood' | 'gas_stove' | 'refrigerator'

export type EquipmentStatus = 'active' | 'isolated' | 'repairing' | 'standby' | 'scrapped'

export type IncidentCategory = 'gas' | 'high_temp' | 'smoke' | 'refrigeration' | 'electrical' | 'other'

export type IncidentStatus =
  | 'pending_confirmation'
  | 'isolated'
  | 'repairing'
  | 'pending_reinspect'
  | 'recovered'
  | 'scrapped'

export interface Kitchen {
  id: string
  name: string
  address: string
  manager_name: string
  created_at: string
  updated_at: string
  version: number
}

export interface Equipment {
  id: string
  kitchen_id: string
  team_id?: string
  name: string
  type: EquipmentType
  serial_number: string
  risk_level: RiskLevel
  status: EquipmentStatus
  location: string
  manufacturer: string
  notes: string
  created_at: string
  updated_at: string
  version: number
}

export interface Incident {
  id: string
  equipment_id: string
  kitchen_id: string
  reporter_id: string
  reporter_name: string
  category: IncidentCategory
  risk_level: RiskLevel
  status: IncidentStatus
  title: string
  description: string
  occurred_at: string
  reported_at: string
  confirmed_at?: string
  isolated_at?: string
  recovered_at?: string
  scrapped_at?: string
  idempotency_key: string
  version: number
}

export interface Repair {
  id: string
  incident_id: string
  equipment_id: string
  started_at: string
  completed_at?: string
  status: string
  steps: RepairStep[]
  parts: PartConsumption[]
  external: ExternalServicePlaceholder[]
}

export interface RepairStep {
  id: string
  repair_id: string
  order_index: number
  operator_id: string
  operator_name: string
  description: string
  duration: number
  performed_at: string
}

export interface PartConsumption {
  id: string
  repair_id: string
  part_name: string
  quantity: number
  unit_price: number
  currency: string
  consumed_at: string
}

export interface ExternalServicePlaceholder {
  id: string
  repair_id: string
  provider: string
  reference_code: string
  note: string
  occurred_at: string
}

export interface InspectionTemplate {
  id: string
  name: string
  items: ChecklistItem[]
  thresholds: ThresholdValue[]
}

export interface ChecklistItem {
  id: string
  name: string
  required: boolean
}

export interface ThresholdValue {
  name: string
  min: number
  max: number
  unit: string
}

export interface InspectionTask {
  id: string
  equipment_id: string
  kitchen_id: string
  template_id: string
  scheduled_at: string
  due_at: string
  status: string
  assignee_id: string
}

export interface Alert {
  id: string
  type: string
  severity: string
  resource: string
  resource_id: string
  kitchen_id: string
  assigned_to: string
  message: string
  status: string
  created_at: string
  updated_at: string
}

export interface TimelineEntry {
  id: string
  incident_id: string
  occurred_at: string
  event_type: string
  actor_id: string
  actor_name: string
  summary: string
}

export interface ListResponse<T> {
  data: T[]
  pagination: {
    page: number
    per_page: number
    total: number
    total_pages: number
  }
}

export interface ApiError {
  error: {
    code: string
    message: string
    field_errors?: Array<{ field: string; tag: string; message: string }>
    request_id?: string
  }
}
