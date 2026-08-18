package application

import (
	"context"
	"errors"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

// ensureIncidentSuspension makes the high-risk incident side effect idempotent
// after the caller has acquired the incident-key gate.
func ensureIncidentSuspension(ctx context.Context, deps *Deps, equipmentID, incidentID domain.ID, startedAt time.Time) error {
	if _, err := deps.Recovery.FindOpenSuspensionByIncident(ctx, incidentID); err == nil {
		return nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	period, err := domain.NewSuspensionPeriod(equipmentID, incidentID, startedAt)
	if err != nil {
		return err
	}
	if err := deps.Recovery.CreateSuspension(ctx, period); err != nil && !errors.Is(err, domain.ErrDuplicate) {
		return err
	}
	return nil
}

type RecoveryService struct {
	deps *Deps
}

func NewRecoveryService(deps *Deps) *RecoveryService {
	return &RecoveryService{deps: deps}
}

type AddEvidenceInput struct {
	IncidentID domain.ID
	Notes      string
	PhotoPath  string
}

// AddEvidence adds a reinspection evidence record. Required before a high-risk
// incident can transition from pending_reinspect to recovered.
func (s *RecoveryService) AddEvidence(ctx context.Context, in AddEvidenceInput, actor domain.Actor) (*domain.ReinspectionEvidence, error) {
	inc, err := s.deps.Incidents.Get(ctx, in.IncidentID)
	if err != nil {
		return nil, err
	}
	if inc.Status != domain.IncidentStatusReinspect {
		return nil, domain.ErrStateTransition
	}
	ev, err := domain.NewReinspectionEvidence(inc.ID, inc.EquipmentID, actor, in.Notes, in.PhotoPath)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Recovery.CreateEvidence(ctx, ev); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "add_evidence", "reinspection_evidence", ev.ID, inc.KitchenID, "", ev.Notes)
	timeline(ctx, s.deps, inc.ID, "evidence.added", actor.ID, actor.Name, "复检证据已上传")
	return ev, nil
}

func (s *RecoveryService) ListEvidence(ctx context.Context, incidentID domain.ID) ([]*domain.ReinspectionEvidence, error) {
	return s.deps.Recovery.ListEvidenceByIncident(ctx, incidentID)
}

type AddAlternativeInput struct {
	IncidentID   domain.ID
	OriginalID   domain.ID
	SubstituteID domain.ID
	Notes        string
}

func (s *RecoveryService) AddAlternative(ctx context.Context, in AddAlternativeInput, actor domain.Actor) (*domain.AlternativeEquipment, error) {
	a, err := domain.NewAlternativeEquipment(in.IncidentID, in.OriginalID, in.SubstituteID, in.Notes)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Recovery.CreateAlternative(ctx, a); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "add_alternative", "alternative_equipment", a.ID, "", "", a.Notes)
	return a, nil
}

func (s *RecoveryService) ListAlternatives(ctx context.Context, incidentID domain.ID) ([]*domain.AlternativeEquipment, error) {
	return s.deps.Recovery.ListAlternativesByIncident(ctx, incidentID)
}

type AddImpactInput struct {
	IncidentID   domain.ID
	ActivityName string
	ImpactType   string
	Description  string
}

func (s *RecoveryService) AddImpact(ctx context.Context, in AddImpactInput, actor domain.Actor) (*domain.ActivityImpact, error) {
	a, err := domain.NewActivityImpact(in.IncidentID, in.ActivityName, in.ImpactType, in.Description)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Recovery.CreateImpact(ctx, a); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "add_impact", "activity_impact", a.ID, "", "", a.ActivityName)
	return a, nil
}

func (s *RecoveryService) ListImpacts(ctx context.Context, incidentID domain.ID) ([]*domain.ActivityImpact, error) {
	return s.deps.Recovery.ListImpactsByIncident(ctx, incidentID)
}

func (s *RecoveryService) ListNotifications(ctx context.Context, incidentID domain.ID) ([]*domain.RecoveryNotification, error) {
	return s.deps.Recovery.ListNotificationsByIncident(ctx, incidentID)
}

// ListInbox returns the local notification inbox contents. Used by the offline
// notification adapter to verify "notifications sent".
func (s *RecoveryService) ListInbox(ctx context.Context) []*domain.RecoveryNotification {
	if s.deps.InboxAdapter == nil {
		return nil
	}
	return s.deps.InboxAdapter.Inbox()
}

// ListSuspensions returns the suspension history of an equipment.
func (s *RecoveryService) ListSuspensions(ctx context.Context, equipmentID domain.ID) ([]*domain.SuspensionPeriod, error) {
	return s.deps.Recovery.ListSuspensionsByEquipment(ctx, equipmentID)
}
