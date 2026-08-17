package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
	"go.uber.org/zap"
)

type IncidentService struct {
	deps *Deps
}

func NewIncidentService(deps *Deps) *IncidentService {
	return &IncidentService{deps: deps}
}

type CreateIncidentInput struct {
	EquipmentID    domain.ID
	Category       domain.IncidentCategory
	RiskLevel      domain.RiskLevel
	Title          string
	Description    string
	OccurredAt     time.Time
	IdempotencyKey string
	PhotoFilenames []string
	PhotoMimeTypes []string
	PhotoPaths     []string
}

// Create reports a new incident. For high-risk categories (gas/high_temp), the
// incident starts in `isolated` and the equipment is also forced to `isolated`.
// An idempotency key is required so retries return the original record.
func (s *IncidentService) Create(ctx context.Context, in CreateIncidentInput, actor domain.Actor) (*domain.Incident, error) {
	if in.IdempotencyKey == "" {
		return nil, domain.ErrInvalidArgument
	}
	// Idempotency: if a previous incident with this key exists, return it.
	if existing, err := s.deps.Incidents.GetByIdempotencyKey(ctx, in.IdempotencyKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	eq, err := s.deps.Equipment.Get(ctx, in.EquipmentID)
	if err != nil {
		return nil, err
	}
	if eq.Status == domain.EquipmentStatusScrapped {
		return nil, fmt.Errorf("equipment %w: cannot report incident on scrapped equipment", domain.ErrInvalidArgument)
	}

	// Determine the effective risk level.
	risk := in.RiskLevel
	if risk == "" || risk == domain.RiskLevelNone {
		risk = domain.RiskLevelMedium
		if in.Category.IsHighRisk() {
			risk = domain.RiskLevelHigh
		}
	}

	inc, err := domain.NewIncident(eq.ID, eq.KitchenID, actor, in.Category, risk, in.Title, in.Description, in.OccurredAt, in.IdempotencyKey)
	if err != nil {
		return nil, err
	}

	// Attach photos in memory (paths are produced by the upload endpoint).
	for i, p := range in.PhotoPaths {
		if i >= len(in.PhotoFilenames) {
			break
		}
		mt := ""
		if i < len(in.PhotoMimeTypes) {
			mt = in.PhotoMimeTypes[i]
		}
		inc.AddPhoto(domain.IncidentPhoto{
			Filename:   in.PhotoFilenames[i],
			MimeType:   mt,
			StoredPath: p,
			UploadedBy: actor.ID,
		})
	}

	// For high-risk, force-isolate the equipment.
	if inc.Category.IsHighRisk() {
		if err := eq.MarkStatus(domain.EquipmentStatusIsolated); err != nil {
			// Already isolated? OK.
			if !errors.Is(err, domain.ErrStateTransition) {
				return nil, err
			}
		}
		if err := s.deps.Equipment.Update(ctx, eq); err != nil {
			return nil, err
		}
		inc.IsolatedAt = s.deps.Clock.Now()
		// Open a suspension period.
		sp, _ := domain.NewSuspensionPeriod(eq.ID, inc.ID, inc.IsolatedAt)
		if sp != nil {
			if err := s.deps.Recovery.CreateSuspension(ctx, sp); err != nil && !errors.Is(err, domain.ErrDuplicate) {
				s.deps.Logger.Warn("create suspension", zap.Error(err))
			}
		}
		// Raise a critical alert for high-risk incidents.
		alert(ctx, s.deps, "high_risk", "critical", "incident", inc.ID, inc.KitchenID, "", "高风险异常已自动隔离: "+inc.Title)
	}

	if err := s.deps.Incidents.Create(ctx, inc); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			// Race: another goroutine inserted with the same idempotency key.
			return s.deps.Incidents.GetByIdempotencyKey(ctx, in.IdempotencyKey)
		}
		return nil, err
	}

	audit(ctx, s.deps, actor, "create", "incident", inc.ID, inc.KitchenID, "", inc.Title)
	timeline(ctx, s.deps, inc.ID, "incident.reported", actor.ID, actor.Name, "异常已上报: "+inc.Title)
	if inc.Category.IsHighRisk() {
		timeline(ctx, s.deps, inc.ID, "incident.isolated", actor.ID, actor.Name, "高风险异常已自动隔离设备")
	}

	return inc, nil
}

func (s *IncidentService) Get(ctx context.Context, id domain.ID) (*domain.Incident, error) {
	return s.deps.Incidents.Get(ctx, id)
}

func (s *IncidentService) List(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.Incident, int64, error) {
	return s.deps.Incidents.List(ctx, page, sort, filters)
}

func (s *IncidentService) ListByEquipment(ctx context.Context, equipmentID domain.ID) ([]*domain.Incident, error) {
	return s.deps.Incidents.ListByEquipment(ctx, equipmentID)
}

// Confirm transitions a non-high-risk incident from pending_confirmation to isolated.
func (s *IncidentService) Confirm(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := inc.Confirm(actor); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusIsolated); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	inc.IsolatedAt = s.deps.Clock.Now()
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	// Open a suspension period if not already open.
	if _, err := s.deps.Recovery.FindOpenSuspensionByIncident(ctx, inc.ID); errors.Is(err, domain.ErrNotFound) {
		sp, _ := domain.NewSuspensionPeriod(eq.ID, inc.ID, inc.IsolatedAt)
		if sp != nil {
			_ = s.deps.Recovery.CreateSuspension(ctx, sp)
		}
	}
	audit(ctx, s.deps, actor, "confirm", "incident", inc.ID, inc.KitchenID, "pending_confirmation", "isolated")
	timeline(ctx, s.deps, inc.ID, "incident.confirmed", actor.ID, actor.Name, "异常已确认并隔离")
	return inc, nil
}

// StartRepair transitions an incident from isolated to repairing.
func (s *IncidentService) StartRepair(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := inc.StartRepair(actor); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusRepairing); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "start_repair", "incident", inc.ID, inc.KitchenID, "isolated", "repairing")
	timeline(ctx, s.deps, inc.ID, "incident.repair_started", actor.ID, actor.Name, "维修已开始")
	return inc, nil
}

// CompleteRepair transitions an incident from repairing to pending_reinspect.
// High-risk incidents cannot skip this stage — they must always pass reinspection.
func (s *IncidentService) CompleteRepair(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := inc.CompleteRepair(actor); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusStandby); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "complete_repair", "incident", inc.ID, inc.KitchenID, "repairing", "pending_reinspect")
	timeline(ctx, s.deps, inc.ID, "incident.repair_completed", actor.ID, actor.Name, "维修已完成，待复检")
	return inc, nil
}

// Recover transitions an incident from pending_reinspect to recovered.
// High-risk incidents require at least one piece of reinspection evidence
// before they can be recovered. The service layer enforces this invariant.
func (s *IncidentService) Recover(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	hasEvidence := false
	if inc.Category.IsHighRisk() {
		evidence, err := s.deps.Recovery.ListEvidenceByIncident(ctx, inc.ID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
		hasEvidence = hasUsableRecoveryEvidence(evidence)
	}
	if err := inc.Recover(actor, hasEvidence); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusActive); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	inc.RecoveredAt = s.deps.Clock.Now()
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	// Close any open suspension period.
	if sp, err := s.deps.Recovery.FindOpenSuspensionByIncident(ctx, inc.ID); err == nil {
		_ = sp.Close(s.deps.Clock.Now())
		_ = s.deps.Recovery.UpdateSuspension(ctx, sp)
	}
	// Send a recovery notification through the offline adapter.
	if s.deps.Notifications != nil {
		// Recipient is the kitchen manager; if not set, use a fallback.
		k, _ := s.deps.Kitchens.GetKitchen(ctx, inc.KitchenID)
		recipient := "kitchen-manager"
		if k != nil && k.ManagerName != "" {
			recipient = k.ManagerName
		}
		n, err := domain.NewRecoveryNotification(inc.ID, eq.ID, inc.KitchenID, "local_inbox", recipient, "设备已恢复使用", "设备 "+eq.Name+" 已恢复使用，可以正常使用。")
		if err == nil {
			_ = s.deps.Recovery.CreateNotification(ctx, n)
			_ = s.deps.Notifications.Send(ctx, n)
		}
	}
	audit(ctx, s.deps, actor, "recover", "incident", inc.ID, inc.KitchenID, "pending_reinspect", "recovered")
	timeline(ctx, s.deps, inc.ID, "incident.recovered", actor.ID, actor.Name, "已确认安全，恢复使用")
	return inc, nil
}

func hasUsableRecoveryEvidence(evidence []*domain.ReinspectionEvidence) bool {
	for _, item := range evidence {
		if item.IsUsableForRecovery() {
			return true
		}
	}
	return false
}

// Scrap transitions an incident to scrapped and the equipment to scrapped.
func (s *IncidentService) Scrap(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := inc.Scrap(actor); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusScrapped); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	if sp, err := s.deps.Recovery.FindOpenSuspensionByIncident(ctx, inc.ID); err == nil {
		_ = sp.Close(s.deps.Clock.Now())
		_ = s.deps.Recovery.UpdateSuspension(ctx, sp)
	}
	audit(ctx, s.deps, actor, "scrap", "incident", inc.ID, inc.KitchenID, "", "scrapped")
	timeline(ctx, s.deps, inc.ID, "incident.scrapped", actor.ID, actor.Name, "设备已报废")
	return inc, nil
}

// ForceIsolate lets an operator push a non-high-risk pending incident into isolated.
func (s *IncidentService) ForceIsolate(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Incident, error) {
	inc, err := s.deps.Incidents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := inc.ForceIsolate(actor); err != nil {
		return nil, err
	}
	eq, err := s.deps.Equipment.Get(ctx, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := eq.MarkStatus(domain.EquipmentStatusIsolated); err != nil {
		if !errors.Is(err, domain.ErrStateTransition) {
			return nil, err
		}
	}
	if err := s.deps.Equipment.Update(ctx, eq); err != nil {
		return nil, err
	}
	inc.IsolatedAt = s.deps.Clock.Now()
	if err := s.deps.Incidents.Update(ctx, inc); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "force_isolate", "incident", inc.ID, inc.KitchenID, "pending_confirmation", "isolated")
	timeline(ctx, s.deps, inc.ID, "incident.isolated", actor.ID, actor.Name, "已强制隔离设备")
	return inc, nil
}

// Timeline returns the event timeline for an incident.
func (s *IncidentService) Timeline(ctx context.Context, id domain.ID) ([]*domain.EventTimelineEntry, error) {
	return s.deps.Timeline.ListByIncident(ctx, id)
}

// ListSuspensions returns the suspension periods for an equipment.
func (s *IncidentService) ListSuspensions(ctx context.Context, equipmentID domain.ID) ([]*domain.SuspensionPeriod, error) {
	return s.deps.Recovery.ListSuspensionsByEquipment(ctx, equipmentID)
}
