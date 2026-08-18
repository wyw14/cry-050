package repository

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

// MemoryStore is the shared, thread-safe in-memory backing store used by all
// in-memory repository implementations. Tests construct one store and pass it
// to all repositories to emulate cross-aggregate transactional behaviour.
type MemoryStore struct {
	mu          sync.RWMutex
	kitchens    map[domain.ID]*domain.Kitchen
	teams       map[domain.ID]*domain.ResponsibleTeam
	equipment   map[domain.ID]*domain.Equipment
	incidents   map[domain.ID]*domain.Incident
	idemIndex   map[string]domain.ID
	repairs     map[domain.ID]*domain.Repair
	templates   map[domain.ID]*domain.InspectionTemplate
	tasks       map[domain.ID]*domain.InspectionTask
	results     map[domain.ID]*domain.InspectionResult
	plans       map[domain.ID]*domain.MaintenancePlan
	evidence    map[domain.ID]*domain.ReinspectionEvidence
	notify      map[domain.ID]*domain.RecoveryNotification
	suspensions map[domain.ID]*domain.SuspensionPeriod
	alternates  map[domain.ID]*domain.AlternativeEquipment
	impacts     map[domain.ID]*domain.ActivityImpact
	audits      []*domain.AuditEntry
	alerts      map[domain.ID]*domain.Alert
	timeline    []*domain.EventTimelineEntry
	profiles    map[domain.ID]*domain.EquipmentProfile
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		kitchens:    make(map[domain.ID]*domain.Kitchen),
		teams:       make(map[domain.ID]*domain.ResponsibleTeam),
		equipment:   make(map[domain.ID]*domain.Equipment),
		incidents:   make(map[domain.ID]*domain.Incident),
		idemIndex:   make(map[string]domain.ID),
		repairs:     make(map[domain.ID]*domain.Repair),
		templates:   make(map[domain.ID]*domain.InspectionTemplate),
		tasks:       make(map[domain.ID]*domain.InspectionTask),
		results:     make(map[domain.ID]*domain.InspectionResult),
		plans:       make(map[domain.ID]*domain.MaintenancePlan),
		evidence:    make(map[domain.ID]*domain.ReinspectionEvidence),
		notify:      make(map[domain.ID]*domain.RecoveryNotification),
		suspensions: make(map[domain.ID]*domain.SuspensionPeriod),
		alternates:  make(map[domain.ID]*domain.AlternativeEquipment),
		impacts:     make(map[domain.ID]*domain.ActivityImpact),
		audits:      make([]*domain.AuditEntry, 0),
		alerts:      make(map[domain.ID]*domain.Alert),
		timeline:    make([]*domain.EventTimelineEntry, 0),
		profiles:    make(map[domain.ID]*domain.EquipmentProfile),
	}
}

// clone helpers — copies the value so callers can mutate freely.
func cloneKitchen(k *domain.Kitchen) *domain.Kitchen              { cp := *k; return &cp }
func cloneTeam(t *domain.ResponsibleTeam) *domain.ResponsibleTeam { cp := *t; return &cp }
func cloneEquipment(e *domain.Equipment) *domain.Equipment        { cp := *e; return &cp }
func cloneIncident(i *domain.Incident) *domain.Incident {
	cp := *i
	if len(i.Photos) > 0 {
		ph := make([]domain.IncidentPhoto, len(i.Photos))
		copy(ph, i.Photos)
		cp.Photos = ph
	}
	return &cp
}
func cloneRepair(r *domain.Repair) *domain.Repair {
	cp := *r
	if len(r.Steps) > 0 {
		s := make([]domain.RepairStep, len(r.Steps))
		copy(s, r.Steps)
		cp.Steps = s
	}
	if len(r.Parts) > 0 {
		p := make([]domain.PartConsumption, len(r.Parts))
		copy(p, r.Parts)
		cp.Parts = p
	}
	if len(r.External) > 0 {
		e := make([]domain.ExternalServicePlaceholder, len(r.External))
		copy(e, r.External)
		cp.External = e
	}
	return &cp
}
func cloneTemplate(t *domain.InspectionTemplate) *domain.InspectionTemplate {
	cp := *t
	if len(t.Items) > 0 {
		i := make([]domain.ChecklistItem, len(t.Items))
		copy(i, t.Items)
		cp.Items = i
	}
	if len(t.Thresholds) > 0 {
		th := make([]domain.ThresholdValue, len(t.Thresholds))
		copy(th, t.Thresholds)
		cp.Thresholds = th
	}
	return &cp
}
func cloneTask(t *domain.InspectionTask) *domain.InspectionTask { cp := *t; return &cp }
func cloneResult(r *domain.InspectionResult) *domain.InspectionResult {
	cp := *r
	if len(r.Values) > 0 {
		v := make(map[string]float64, len(r.Values))
		for k, val := range r.Values {
			v[k] = val
		}
		cp.Values = v
	}
	if len(r.Booleans) > 0 {
		b := make(map[string]bool, len(r.Booleans))
		for k, val := range r.Booleans {
			b[k] = val
		}
		cp.Booleans = b
	}
	return &cp
}
func clonePlan(p *domain.MaintenancePlan) *domain.MaintenancePlan               { cp := *p; return &cp }
func cloneEvidence(e *domain.ReinspectionEvidence) *domain.ReinspectionEvidence { cp := *e; return &cp }
func cloneNotify(n *domain.RecoveryNotification) *domain.RecoveryNotification   { cp := *n; return &cp }
func cloneSuspension(s *domain.SuspensionPeriod) *domain.SuspensionPeriod       { cp := *s; return &cp }
func cloneAlt(a *domain.AlternativeEquipment) *domain.AlternativeEquipment      { cp := *a; return &cp }
func cloneImpact(i *domain.ActivityImpact) *domain.ActivityImpact               { cp := *i; return &cp }
func cloneAudit(a *domain.AuditEntry) *domain.AuditEntry                        { cp := *a; return &cp }
func cloneAlert(a *domain.Alert) *domain.Alert                                  { cp := *a; return &cp }
func cloneTimeline(e *domain.EventTimelineEntry) *domain.EventTimelineEntry     { cp := *e; return &cp }
func cloneProfile(p *domain.EquipmentProfile) *domain.EquipmentProfile {
	return p.Snapshot()
}

func cloneProfileMetadata(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func mergeProfileMetadata(base, patch map[string]string) map[string]string {
	out := cloneProfileMetadata(base)
	if out == nil {
		out = make(map[string]string, len(patch))
	}
	for key, value := range patch {
		out[key] = value
	}
	return out
}

func removeProfileMetadata(src map[string]string, keys ...string) map[string]string {
	out := cloneProfileMetadata(src)
	for _, key := range keys {
		delete(out, key)
	}
	return out
}

func profileMetadataEqual(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func profileMetadataKeys(src map[string]string) []string {
	out := make([]string, 0, len(src))
	for key := range src {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// MemoryKitchenRepository implements domain.KitchenRepository.
type MemoryKitchenRepository struct {
	store *MemoryStore
}

func NewMemoryKitchenRepository(s *MemoryStore) *MemoryKitchenRepository {
	return &MemoryKitchenRepository{store: s}
}

func (r *MemoryKitchenRepository) CreateKitchen(ctx context.Context, k *domain.Kitchen) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.kitchens[k.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.kitchens[k.ID] = cloneKitchen(k)
	return nil
}

func (r *MemoryKitchenRepository) UpdateKitchen(ctx context.Context, k *domain.Kitchen) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.kitchens[k.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != k.Version {
		return domain.ErrConflict
	}
	k.Version++
	k.UpdatedAt = time.Now().UTC()
	r.store.kitchens[k.ID] = cloneKitchen(k)
	return nil
}

func (r *MemoryKitchenRepository) GetKitchen(ctx context.Context, id domain.ID) (*domain.Kitchen, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	k, ok := r.store.kitchens[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneKitchen(k), nil
}

func (r *MemoryKitchenRepository) ListKitchens(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.Kitchen, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Kitchen, 0, len(r.store.kitchens))
	for _, k := range r.store.kitchens {
		if !filterKitchen(k, filters) {
			continue
		}
		out = append(out, cloneKitchen(k))
	}
	sortKitchens(out, sortReq)
	total := int64(len(out))
	page = page.Normalize()
	off := page.Offset
	if off >= len(out) {
		return []*domain.Kitchen{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryKitchenRepository) DeleteKitchen(ctx context.Context, id domain.ID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.kitchens[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.kitchens, id)
	return nil
}

func (r *MemoryKitchenRepository) CreateTeam(ctx context.Context, t *domain.ResponsibleTeam) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.teams[t.ID]; ok {
		return domain.ErrDuplicate
	}
	if _, ok := r.store.kitchens[t.KitchenID]; !ok {
		return domain.ErrInvalidArgument
	}
	r.store.teams[t.ID] = cloneTeam(t)
	return nil
}

func (r *MemoryKitchenRepository) GetTeam(ctx context.Context, id domain.ID) (*domain.ResponsibleTeam, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	t, ok := r.store.teams[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneTeam(t), nil
}

func (r *MemoryKitchenRepository) ListTeamsByKitchen(ctx context.Context, kitchenID domain.ID) ([]*domain.ResponsibleTeam, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.ResponsibleTeam, 0)
	for _, t := range r.store.teams {
		if t.KitchenID == kitchenID {
			out = append(out, cloneTeam(t))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func filterKitchen(k *domain.Kitchen, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "name":
			if val != "" && !strings.Contains(strings.ToLower(k.Name), strings.ToLower(val)) {
				return false
			}
		case "manager":
			if val != "" && !strings.EqualFold(k.ManagerName, val) {
				return false
			}
		}
	}
	return true
}

func sortKitchens(out []*domain.Kitchen, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "name":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Name > out[j].Name
			}
			return out[i].Name < out[j].Name
		})
	case "created_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].CreatedAt.After(out[j].CreatedAt)
			}
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		})
	}
}

// MemoryEquipmentRepository implements domain.EquipmentRepository.
type MemoryEquipmentRepository struct {
	store *MemoryStore
}

func NewMemoryEquipmentRepository(s *MemoryStore) *MemoryEquipmentRepository {
	return &MemoryEquipmentRepository{store: s}
}

func (r *MemoryEquipmentRepository) Create(ctx context.Context, e *domain.Equipment) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.equipment[e.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.equipment[e.ID] = cloneEquipment(e)
	return nil
}

func (r *MemoryEquipmentRepository) Update(ctx context.Context, e *domain.Equipment) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.equipment[e.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != e.Version {
		return domain.ErrConflict
	}
	e.Version++
	e.UpdatedAt = time.Now().UTC()
	r.store.equipment[e.ID] = cloneEquipment(e)
	return nil
}

func (r *MemoryEquipmentRepository) Get(ctx context.Context, id domain.ID) (*domain.Equipment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	e, ok := r.store.equipment[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneEquipment(e), nil
}

func (r *MemoryEquipmentRepository) List(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.Equipment, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Equipment, 0, len(r.store.equipment))
	for _, e := range r.store.equipment {
		if !filterEquipment(e, filters) {
			continue
		}
		out = append(out, cloneEquipment(e))
	}
	sortEquipment(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.Equipment{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryEquipmentRepository) Delete(ctx context.Context, id domain.ID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.equipment[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.equipment, id)
	return nil
}

func (r *MemoryEquipmentRepository) ListByKitchen(ctx context.Context, kitchenID domain.ID) ([]*domain.Equipment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Equipment, 0)
	for _, e := range r.store.equipment {
		if e.KitchenID == kitchenID {
			out = append(out, cloneEquipment(e))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r *MemoryEquipmentRepository) ListByStatus(ctx context.Context, status domain.EquipmentStatus) ([]*domain.Equipment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Equipment, 0)
	for _, e := range r.store.equipment {
		if e.Status == status {
			out = append(out, cloneEquipment(e))
		}
	}
	return out, nil
}

func filterEquipment(e *domain.Equipment, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "kitchen_id":
			if val != "" && string(e.KitchenID) != val {
				return false
			}
		case "status":
			if val != "" && string(e.Status) != val {
				return false
			}
		case "type":
			if val != "" && string(e.Type) != val {
				return false
			}
		case "risk":
			if val != "" && string(e.RiskLevel) != val {
				return false
			}
		case "name":
			if val != "" && !strings.Contains(strings.ToLower(e.Name), strings.ToLower(val)) {
				return false
			}
		}
	}
	return true
}

func sortEquipment(out []*domain.Equipment, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "name":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Name > out[j].Name
			}
			return out[i].Name < out[j].Name
		})
	case "created_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].CreatedAt.After(out[j].CreatedAt)
			}
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		})
	case "status":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Status > out[j].Status
			}
			return out[i].Status < out[j].Status
		})
	}
}

// MemoryIncidentRepository implements domain.IncidentRepository.
type MemoryIncidentRepository struct {
	store *MemoryStore
}

func NewMemoryIncidentRepository(s *MemoryStore) *MemoryIncidentRepository {
	return &MemoryIncidentRepository{store: s}
}

func (r *MemoryIncidentRepository) Create(ctx context.Context, i *domain.Incident) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.incidents[i.ID]; ok {
		return domain.ErrDuplicate
	}
	if existing, ok := r.store.idemIndex[i.IdempotencyKey]; ok {
		_ = existing
		return domain.ErrDuplicate
	}
	r.store.incidents[i.ID] = cloneIncident(i)
	r.store.idemIndex[i.IdempotencyKey] = i.ID
	return nil
}

func (r *MemoryIncidentRepository) Update(ctx context.Context, i *domain.Incident) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.incidents[i.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != i.Version {
		return domain.ErrConflict
	}
	i.Version++
	i.UpdatedAt = time.Now().UTC()
	r.store.incidents[i.ID] = cloneIncident(i)
	return nil
}

func (r *MemoryIncidentRepository) Get(ctx context.Context, id domain.ID) (*domain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	i, ok := r.store.incidents[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneIncident(i), nil
}

func (r *MemoryIncidentRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	id, ok := r.store.idemIndex[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneIncident(r.store.incidents[id]), nil
}

func (r *MemoryIncidentRepository) List(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.Incident, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Incident, 0, len(r.store.incidents))
	for _, i := range r.store.incidents {
		if !filterIncident(i, filters) {
			continue
		}
		out = append(out, cloneIncident(i))
	}
	sortIncidents(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.Incident{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryIncidentRepository) ListByEquipment(ctx context.Context, equipmentID domain.ID) ([]*domain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Incident, 0)
	for _, i := range r.store.incidents {
		if i.EquipmentID == equipmentID {
			out = append(out, cloneIncident(i))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ReportedAt.Before(out[j].ReportedAt) })
	return out, nil
}

func (r *MemoryIncidentRepository) ListByStatus(ctx context.Context, status domain.IncidentStatus) ([]*domain.Incident, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Incident, 0)
	for _, i := range r.store.incidents {
		if i.Status == status {
			out = append(out, cloneIncident(i))
		}
	}
	return out, nil
}

func (r *MemoryIncidentRepository) Delete(ctx context.Context, id domain.ID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.incidents[id]; !ok {
		return domain.ErrNotFound
	}
	i := r.store.incidents[id]
	delete(r.store.incidents, id)
	delete(r.store.idemIndex, i.IdempotencyKey)
	return nil
}

func filterIncident(i *domain.Incident, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "kitchen_id":
			if val != "" && string(i.KitchenID) != val {
				return false
			}
		case "equipment_id":
			if val != "" && string(i.EquipmentID) != val {
				return false
			}
		case "status":
			if val != "" && string(i.Status) != val {
				return false
			}
		case "category":
			if val != "" && string(i.Category) != val {
				return false
			}
		case "risk":
			if val != "" && string(i.RiskLevel) != val {
				return false
			}
		case "title":
			if val != "" && !strings.Contains(strings.ToLower(i.Title), strings.ToLower(val)) {
				return false
			}
		}
	}
	return true
}

func sortIncidents(out []*domain.Incident, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "title":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Title > out[j].Title
			}
			return out[i].Title < out[j].Title
		})
	case "reported_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].ReportedAt.After(out[j].ReportedAt)
			}
			return out[i].ReportedAt.Before(out[j].ReportedAt)
		})
	case "status":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Status > out[j].Status
			}
			return out[i].Status < out[j].Status
		})
	}
}

// MemoryRepairRepository implements domain.RepairRepository.
type MemoryRepairRepository struct {
	store *MemoryStore
}

func NewMemoryRepairRepository(s *MemoryStore) *MemoryRepairRepository {
	return &MemoryRepairRepository{store: s}
}

func (r *MemoryRepairRepository) Create(ctx context.Context, rp *domain.Repair) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.repairs[rp.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.repairs[rp.ID] = cloneRepair(rp)
	return nil
}

func (r *MemoryRepairRepository) Update(ctx context.Context, rp *domain.Repair) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.repairs[rp.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != rp.Version {
		return domain.ErrConflict
	}
	rp.Version++
	rp.UpdatedAt = time.Now().UTC()
	r.store.repairs[rp.ID] = cloneRepair(rp)
	return nil
}

func (r *MemoryRepairRepository) Get(ctx context.Context, id domain.ID) (*domain.Repair, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	rp, ok := r.store.repairs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneRepair(rp), nil
}

func (r *MemoryRepairRepository) GetByIncident(ctx context.Context, incidentID domain.ID) (*domain.Repair, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for _, rp := range r.store.repairs {
		if rp.IncidentID == incidentID {
			return cloneRepair(rp), nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *MemoryRepairRepository) List(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.Repair, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Repair, 0, len(r.store.repairs))
	for _, rp := range r.store.repairs {
		if !filterRepair(rp, filters) {
			continue
		}
		out = append(out, cloneRepair(rp))
	}
	sortRepairs(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.Repair{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryRepairRepository) Delete(ctx context.Context, id domain.ID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.repairs[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.repairs, id)
	return nil
}

func filterRepair(rp *domain.Repair, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "incident_id":
			if val != "" && string(rp.IncidentID) != val {
				return false
			}
		case "equipment_id":
			if val != "" && string(rp.EquipmentID) != val {
				return false
			}
		case "status":
			if val != "" && rp.Status != val {
				return false
			}
		}
	}
	return true
}

func sortRepairs(out []*domain.Repair, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "started_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].StartedAt.After(out[j].StartedAt)
			}
			return out[i].StartedAt.Before(out[j].StartedAt)
		})
	case "status":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Status > out[j].Status
			}
			return out[i].Status < out[j].Status
		})
	}
}

// MemoryInspectionRepository implements domain.InspectionRepository.
type MemoryInspectionRepository struct {
	store *MemoryStore
}

func NewMemoryInspectionRepository(s *MemoryStore) *MemoryInspectionRepository {
	return &MemoryInspectionRepository{store: s}
}

func (r *MemoryInspectionRepository) CreateTemplate(ctx context.Context, t *domain.InspectionTemplate) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.templates[t.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.templates[t.ID] = cloneTemplate(t)
	return nil
}

func (r *MemoryInspectionRepository) GetTemplate(ctx context.Context, id domain.ID) (*domain.InspectionTemplate, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	t, ok := r.store.templates[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneTemplate(t), nil
}

func (r *MemoryInspectionRepository) ListTemplates(ctx context.Context, page domain.Page) ([]*domain.InspectionTemplate, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.InspectionTemplate, 0, len(r.store.templates))
	for _, t := range r.store.templates {
		out = append(out, cloneTemplate(t))
	}
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.InspectionTemplate{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryInspectionRepository) CreateTask(ctx context.Context, t *domain.InspectionTask) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.tasks[t.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.tasks[t.ID] = cloneTask(t)
	return nil
}

func (r *MemoryInspectionRepository) UpdateTask(ctx context.Context, t *domain.InspectionTask) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.tasks[t.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != t.Version {
		return domain.ErrConflict
	}
	t.Version++
	t.UpdatedAt = time.Now().UTC()
	r.store.tasks[t.ID] = cloneTask(t)
	return nil
}

func (r *MemoryInspectionRepository) GetTask(ctx context.Context, id domain.ID) (*domain.InspectionTask, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	t, ok := r.store.tasks[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneTask(t), nil
}

func (r *MemoryInspectionRepository) ListTasks(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.InspectionTask, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.InspectionTask, 0, len(r.store.tasks))
	for _, t := range r.store.tasks {
		if !filterTask(t, filters) {
			continue
		}
		out = append(out, cloneTask(t))
	}
	sortTasks(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.InspectionTask{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryInspectionRepository) ListTasksByEquipment(ctx context.Context, equipmentID domain.ID) ([]*domain.InspectionTask, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.InspectionTask, 0)
	for _, t := range r.store.tasks {
		if t.EquipmentID == equipmentID {
			out = append(out, cloneTask(t))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ScheduledAt.Before(out[j].ScheduledAt) })
	return out, nil
}

func (r *MemoryInspectionRepository) CreateResult(ctx context.Context, res *domain.InspectionResult) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.results[res.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.results[res.ID] = cloneResult(res)
	return nil
}

func (r *MemoryInspectionRepository) ListResultsByEquipment(ctx context.Context, equipmentID domain.ID) ([]*domain.InspectionResult, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.InspectionResult, 0)
	for _, r := range r.store.results {
		if r.EquipmentID == equipmentID {
			out = append(out, cloneResult(r))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].InspectedAt.Before(out[j].InspectedAt) })
	return out, nil
}

func (r *MemoryInspectionRepository) CreatePlan(ctx context.Context, p *domain.MaintenancePlan) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.plans[p.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.plans[p.ID] = clonePlan(p)
	return nil
}

func (r *MemoryInspectionRepository) UpdatePlan(ctx context.Context, p *domain.MaintenancePlan) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	ex, ok := r.store.plans[p.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if ex.Version != p.Version {
		return domain.ErrConflict
	}
	p.Version++
	p.UpdatedAt = time.Now().UTC()
	r.store.plans[p.ID] = clonePlan(p)
	return nil
}

func (r *MemoryInspectionRepository) ListPlans(ctx context.Context, page domain.Page) ([]*domain.MaintenancePlan, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.MaintenancePlan, 0, len(r.store.plans))
	for _, p := range r.store.plans {
		out = append(out, clonePlan(p))
	}
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.MaintenancePlan{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func filterTask(t *domain.InspectionTask, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "kitchen_id":
			if val != "" && string(t.KitchenID) != val {
				return false
			}
		case "equipment_id":
			if val != "" && string(t.EquipmentID) != val {
				return false
			}
		case "status":
			if val != "" && t.Status != val {
				return false
			}
		}
	}
	return true
}

func sortTasks(out []*domain.InspectionTask, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "scheduled_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].ScheduledAt.After(out[j].ScheduledAt)
			}
			return out[i].ScheduledAt.Before(out[j].ScheduledAt)
		})
	case "status":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Status > out[j].Status
			}
			return out[i].Status < out[j].Status
		})
	}
}

// MemoryRecoveryRepository implements domain.RecoveryRepository.
type MemoryRecoveryRepository struct {
	store *MemoryStore
}

func NewMemoryRecoveryRepository(s *MemoryStore) *MemoryRecoveryRepository {
	return &MemoryRecoveryRepository{store: s}
}

func (r *MemoryRecoveryRepository) CreateEvidence(ctx context.Context, e *domain.ReinspectionEvidence) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.evidence[e.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.evidence[e.ID] = cloneEvidence(e)
	return nil
}

func (r *MemoryRecoveryRepository) ListEvidenceByIncident(ctx context.Context, incidentID domain.ID) ([]*domain.ReinspectionEvidence, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.ReinspectionEvidence, 0)
	for _, e := range r.store.evidence {
		if e.IncidentID == incidentID {
			out = append(out, cloneEvidence(e))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *MemoryRecoveryRepository) CreateNotification(ctx context.Context, n *domain.RecoveryNotification) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.notify[n.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.notify[n.ID] = cloneNotify(n)
	return nil
}

func (r *MemoryRecoveryRepository) ListNotificationsByIncident(ctx context.Context, incidentID domain.ID) ([]*domain.RecoveryNotification, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.RecoveryNotification, 0)
	for _, n := range r.store.notify {
		if n.IncidentID == incidentID {
			out = append(out, cloneNotify(n))
		}
	}
	return out, nil
}

func (r *MemoryRecoveryRepository) ListPendingNotifications(ctx context.Context) ([]*domain.RecoveryNotification, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.RecoveryNotification, 0)
	for _, n := range r.store.notify {
		if n.Status == "queued" {
			out = append(out, cloneNotify(n))
		}
	}
	return out, nil
}

func (r *MemoryRecoveryRepository) UpdateNotification(ctx context.Context, n *domain.RecoveryNotification) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.notify[n.ID]; !ok {
		return domain.ErrNotFound
	}
	r.store.notify[n.ID] = cloneNotify(n)
	return nil
}

func (r *MemoryRecoveryRepository) CreateSuspension(ctx context.Context, s *domain.SuspensionPeriod) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.suspensions[s.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.suspensions[s.ID] = cloneSuspension(s)
	return nil
}

func (r *MemoryRecoveryRepository) UpdateSuspension(ctx context.Context, s *domain.SuspensionPeriod) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.suspensions[s.ID]; !ok {
		return domain.ErrNotFound
	}
	r.store.suspensions[s.ID] = cloneSuspension(s)
	return nil
}

func (r *MemoryRecoveryRepository) ListSuspensionsByEquipment(ctx context.Context, equipmentID domain.ID) ([]*domain.SuspensionPeriod, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.SuspensionPeriod, 0)
	for _, s := range r.store.suspensions {
		if s.EquipmentID == equipmentID {
			out = append(out, cloneSuspension(s))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.Before(out[j].StartedAt) })
	return out, nil
}

func (r *MemoryRecoveryRepository) FindOpenSuspensionByIncident(ctx context.Context, incidentID domain.ID) (*domain.SuspensionPeriod, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for _, s := range r.store.suspensions {
		if s.IncidentID == incidentID && s.EndedAt.IsZero() {
			return cloneSuspension(s), nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *MemoryRecoveryRepository) CreateAlternative(ctx context.Context, a *domain.AlternativeEquipment) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.alternates[a.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.alternates[a.ID] = cloneAlt(a)
	return nil
}

func (r *MemoryRecoveryRepository) ListAlternativesByIncident(ctx context.Context, incidentID domain.ID) ([]*domain.AlternativeEquipment, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AlternativeEquipment, 0)
	for _, a := range r.store.alternates {
		if a.IncidentID == incidentID {
			out = append(out, cloneAlt(a))
		}
	}
	return out, nil
}

func (r *MemoryRecoveryRepository) CreateImpact(ctx context.Context, a *domain.ActivityImpact) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.impacts[a.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.impacts[a.ID] = cloneImpact(a)
	return nil
}

func (r *MemoryRecoveryRepository) ListImpactsByIncident(ctx context.Context, incidentID domain.ID) ([]*domain.ActivityImpact, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.ActivityImpact, 0)
	for _, a := range r.store.impacts {
		if a.IncidentID == incidentID {
			out = append(out, cloneImpact(a))
		}
	}
	return out, nil
}

// MemoryAuditRepository implements domain.AuditRepository.
type MemoryAuditRepository struct {
	store *MemoryStore
}

func NewMemoryAuditRepository(s *MemoryStore) *MemoryAuditRepository {
	return &MemoryAuditRepository{store: s}
}

func (r *MemoryAuditRepository) Append(ctx context.Context, e *domain.AuditEntry) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.audits = append(r.store.audits, cloneAudit(e))
	return nil
}

func (r *MemoryAuditRepository) List(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.AuditEntry, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AuditEntry, 0, len(r.store.audits))
	for _, a := range r.store.audits {
		if !filterAudit(a, filters) {
			continue
		}
		out = append(out, cloneAudit(a))
	}
	sortAudit(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.AuditEntry{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryAuditRepository) ListByResource(ctx context.Context, resource string, resourceID domain.ID) ([]*domain.AuditEntry, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AuditEntry, 0)
	for _, a := range r.store.audits {
		if a.Resource == resource && a.ResourceID == resourceID {
			out = append(out, cloneAudit(a))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	return out, nil
}

func filterAudit(a *domain.AuditEntry, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "actor_id":
			if val != "" && a.ActorID != val {
				return false
			}
		case "action":
			if val != "" && a.Action != val {
				return false
			}
		case "resource":
			if val != "" && a.Resource != val {
				return false
			}
		case "resource_id":
			if val != "" && string(a.ResourceID) != val {
				return false
			}
		}
	}
	return true
}

func sortAudit(out []*domain.AuditEntry, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "occurred_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].OccurredAt.After(out[j].OccurredAt)
			}
			return out[i].OccurredAt.Before(out[j].OccurredAt)
		})
	case "action":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].Action > out[j].Action
			}
			return out[i].Action < out[j].Action
		})
	}
}

// MemoryAlertRepository implements domain.AlertRepository.
type MemoryAlertRepository struct {
	store *MemoryStore
}

func NewMemoryAlertRepository(s *MemoryStore) *MemoryAlertRepository {
	return &MemoryAlertRepository{store: s}
}

func (r *MemoryAlertRepository) Create(ctx context.Context, a *domain.Alert) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.alerts[a.ID]; ok {
		return domain.ErrDuplicate
	}
	r.store.alerts[a.ID] = cloneAlert(a)
	return nil
}

func (r *MemoryAlertRepository) Update(ctx context.Context, a *domain.Alert) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.alerts[a.ID]; !ok {
		return domain.ErrNotFound
	}
	r.store.alerts[a.ID] = cloneAlert(a)
	return nil
}

func (r *MemoryAlertRepository) List(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.Alert, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Alert, 0, len(r.store.alerts))
	for _, a := range r.store.alerts {
		if !filterAlert(a, filters) {
			continue
		}
		out = append(out, cloneAlert(a))
	}
	sortAlerts(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.Alert{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryAlertRepository) ListByAssignee(ctx context.Context, assignee string) ([]*domain.Alert, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Alert, 0)
	for _, a := range r.store.alerts {
		if a.AssignedTo == assignee {
			out = append(out, cloneAlert(a))
		}
	}
	return out, nil
}

func (r *MemoryAlertRepository) ListOpen(ctx context.Context) ([]*domain.Alert, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Alert, 0)
	for _, a := range r.store.alerts {
		if a.Status == "open" {
			out = append(out, cloneAlert(a))
		}
	}
	return out, nil
}

func (r *MemoryAlertRepository) Delete(ctx context.Context, id domain.ID) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.alerts[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.alerts, id)
	return nil
}

func filterAlert(a *domain.Alert, f domain.Filter) bool {
	for key, val := range f {
		switch key {
		case "assigned_to":
			if val != "" && a.AssignedTo != val {
				return false
			}
		case "status":
			if val != "" && a.Status != val {
				return false
			}
		case "type":
			if val != "" && a.Type != val {
				return false
			}
		case "severity":
			if val != "" && a.Severity != val {
				return false
			}
		}
	}
	return true
}

func sortAlerts(out []*domain.Alert, s domain.Sort) {
	field, desc := s.Field, s.Direction == "desc"
	switch field {
	case "created_at", "":
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return out[i].CreatedAt.After(out[j].CreatedAt)
			}
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		})
	case "severity":
		sev := func(s string) int {
			switch s {
			case "critical":
				return 3
			case "warning":
				return 2
			case "info":
				return 1
			}
			return 0
		}
		sort.Slice(out, func(i, j int) bool {
			if desc {
				return sev(out[i].Severity) > sev(out[j].Severity)
			}
			return sev(out[i].Severity) < sev(out[j].Severity)
		})
	}
}

// MemoryTimelineRepository implements domain.TimelineRepository.
type MemoryTimelineRepository struct {
	store *MemoryStore
}

func NewMemoryTimelineRepository(s *MemoryStore) *MemoryTimelineRepository {
	return &MemoryTimelineRepository{store: s}
}

func (r *MemoryTimelineRepository) Append(ctx context.Context, e *domain.EventTimelineEntry) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.timeline = append(r.store.timeline, cloneTimeline(e))
	return nil
}

func (r *MemoryTimelineRepository) ListByIncident(ctx context.Context, incidentID domain.ID) ([]*domain.EventTimelineEntry, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.EventTimelineEntry, 0)
	for _, e := range r.store.timeline {
		if e.IncidentID == incidentID {
			out = append(out, cloneTimeline(e))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	return out, nil
}

// MemoryProfileRepository implements domain.ProfileRepository.
type MemoryProfileRepository struct {
	store *MemoryStore
}

func NewMemoryProfileRepository(s *MemoryStore) *MemoryProfileRepository {
	return &MemoryProfileRepository{store: s}
}

func (r *MemoryProfileRepository) Upsert(ctx context.Context, p *domain.EquipmentProfile) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if ex, ok := r.store.profiles[p.EquipmentID]; ok {
		p.ID = ex.ID
		p.CreatedAt = ex.CreatedAt
		p.UpdatedAt = time.Now().UTC()
		r.store.profiles[p.EquipmentID] = cloneProfile(p)
		return nil
	}
	r.store.profiles[p.EquipmentID] = cloneProfile(p)
	return nil
}

func (r *MemoryProfileRepository) Get(ctx context.Context, equipmentID domain.ID) (*domain.EquipmentProfile, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	p, ok := r.store.profiles[equipmentID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneProfile(p), nil
}

func (r *MemoryProfileRepository) List(ctx context.Context, page domain.Page) ([]*domain.EquipmentProfile, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.EquipmentProfile, 0, len(r.store.profiles))
	for _, p := range r.store.profiles {
		out = append(out, cloneProfile(p))
	}
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.EquipmentProfile{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryProfileRepository) MaintenanceCost(ctx context.Context, equipmentID domain.ID) (*domain.MaintenanceCostSummary, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	summary := &domain.MaintenanceCostSummary{
		EquipmentID: equipmentID,
		Currency:    "CNY",
	}
	for _, rp := range r.store.repairs {
		if rp.EquipmentID != equipmentID {
			continue
		}
		summary.TotalPartsCost += rp.TotalPartsCost()
		summary.TotalRepairs++
		if summary.FirstRepairAt.IsZero() || rp.StartedAt.Before(summary.FirstRepairAt) {
			summary.FirstRepairAt = rp.StartedAt
		}
		if rp.StartedAt.After(summary.LastRepairAt) {
			summary.LastRepairAt = rp.StartedAt
		}
	}
	return summary, nil
}

func (r *MemoryProfileRepository) AppendAudit(ctx context.Context, e *domain.AuditEntry) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.audits = append(r.store.audits, cloneAudit(e))
	return nil
}

func (r *MemoryProfileRepository) ListAudit(ctx context.Context, page domain.Page, sortReq domain.Sort, filters domain.Filter) ([]*domain.AuditEntry, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AuditEntry, 0, len(r.store.audits))
	for _, a := range r.store.audits {
		if !filterAudit(a, filters) {
			continue
		}
		out = append(out, cloneAudit(a))
	}
	sortAudit(out, sortReq)
	total := int64(len(out))
	off := page.Offset
	if off >= len(out) {
		return []*domain.AuditEntry{}, total, nil
	}
	limit := page.Limit
	if off+limit > len(out) {
		limit = len(out) - off
	}
	return out[off : off+limit], total, nil
}

func (r *MemoryProfileRepository) ExportAudit(ctx context.Context, filters domain.Filter) ([]*domain.AuditExportRow, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AuditExportRow, 0, len(r.store.audits))
	for _, a := range r.store.audits {
		if !filterAudit(a, filters) {
			continue
		}
		out = append(out, &domain.AuditExportRow{
			OccurredAt: a.OccurredAt,
			ActorID:    a.ActorID,
			ActorName:  a.ActorName,
			ActorRole:  a.ActorRole,
			Action:     a.Action,
			Resource:   a.Resource,
			ResourceID: string(a.ResourceID),
			KitchenID:  string(a.KitchenID),
			Before:     a.Before,
			After:      a.After,
			RequestID:  a.RequestID,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	return out, nil
}

// Compile-time interface checks.
var (
	_ domain.KitchenRepository    = (*MemoryKitchenRepository)(nil)
	_ domain.EquipmentRepository  = (*MemoryEquipmentRepository)(nil)
	_ domain.IncidentRepository   = (*MemoryIncidentRepository)(nil)
	_ domain.RepairRepository     = (*MemoryRepairRepository)(nil)
	_ domain.InspectionRepository = (*MemoryInspectionRepository)(nil)
	_ domain.RecoveryRepository   = (*MemoryRecoveryRepository)(nil)
	_ domain.AuditRepository      = (*MemoryAuditRepository)(nil)
	_ domain.AlertRepository      = (*MemoryAlertRepository)(nil)
	_ domain.TimelineRepository   = (*MemoryTimelineRepository)(nil)
	_ domain.ProfileRepository    = (*MemoryProfileRepository)(nil)
)
