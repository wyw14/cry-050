package domain

import (
	"context"
	"time"
)

// IncidentStatus is the lifecycle of an incident.
type IncidentStatus string

const (
	IncidentStatusPending   IncidentStatus = "pending_confirmation"
	IncidentStatusIsolated  IncidentStatus = "isolated"
	IncidentStatusRepairing IncidentStatus = "repairing"
	IncidentStatusReinspect IncidentStatus = "pending_reinspect"
	IncidentStatusRecovered IncidentStatus = "recovered"
	IncidentStatusScrapped  IncidentStatus = "scrapped"
)

func (s IncidentStatus) Valid() bool {
	switch s {
	case IncidentStatusPending, IncidentStatusIsolated, IncidentStatusRepairing, IncidentStatusReinspect, IncidentStatusRecovered, IncidentStatusScrapped:
		return true
	}
	return false
}

// IncidentPhoto is a photo attached to an incident.
type IncidentPhoto struct {
	ID         ID
	IncidentID ID
	Filename   string
	MimeType   string
	StoredPath string
	UploadedBy string
	CreatedAt  time.Time
}

// Incident represents an abnormal event for a piece of equipment.
type Incident struct {
	ID             ID
	EquipmentID    ID
	KitchenID      ID
	ReporterID     string
	ReporterName   string
	Category       IncidentCategory
	RiskLevel      RiskLevel
	Status         IncidentStatus
	Title          string
	Description    string
	OccurredAt     time.Time
	ReportedAt     time.Time
	ConfirmedAt    time.Time
	IsolatedAt     time.Time
	RecoveredAt    time.Time
	ScrappedAt     time.Time
	IdempotencyKey string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Version        int
	Photos         []IncidentPhoto
}

// NewIncident constructs an incident. The initial status is pending_confirmation
// unless the category is high-risk, in which case the initial status is isolated
// (the equipment is also marked isolated by the service layer).
func NewIncident(equipmentID, kitchenID ID, reporter Actor, category IncidentCategory, risk RiskLevel, title, description string, occurredAt time.Time, idempotencyKey string) (*Incident, error) {
	if equipmentID.IsZero() || kitchenID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if !category.Valid() {
		return nil, ErrInvalidArgument
	}
	if !risk.Valid() {
		return nil, ErrInvalidArgument
	}
	if title == "" {
		return nil, ErrInvalidArgument
	}
	if idempotencyKey == "" {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	if occurredAt.IsZero() {
		occurredAt = now
	}
	if occurredAt.After(now.Add(5 * time.Minute)) {
		return nil, ErrInvalidArgument
	}
	initial := initialIncidentState(category, now)
	if err := initial.Validate(category); err != nil {
		return nil, err
	}
	return &Incident{
		ID:             NewID(),
		EquipmentID:    equipmentID,
		KitchenID:      kitchenID,
		ReporterID:     reporter.ID,
		ReporterName:   reporter.Name,
		Category:       category,
		RiskLevel:      risk,
		Status:         initial.Status,
		Title:          title,
		Description:    description,
		OccurredAt:     occurredAt,
		ReportedAt:     now,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
		IsolatedAt:     initial.IsolatedAt,
	}, nil
}

type InitialIncidentState struct {
	Status     IncidentStatus
	IsolatedAt time.Time
	NeedsAudit bool
}

func initialIncidentState(category IncidentCategory, now time.Time) InitialIncidentState {
	state := InitialIncidentState{Status: IncidentStatusPending}
	if category.IsHighRisk() {
		state.Status = IncidentStatusIsolated
		state.IsolatedAt = now
		state.NeedsAudit = true
	}
	return state
}

func (s InitialIncidentState) IsImmediatelyUnavailable() bool {
	return s.Status == IncidentStatusIsolated || s.Status == IncidentStatusRepairing
}

func (s InitialIncidentState) RequiresIsolationAudit() bool {
	return s.NeedsAudit && !s.IsolatedAt.IsZero()
}

func (s InitialIncidentState) Validate(category IncidentCategory) error {
	if !s.Status.Valid() {
		return ErrInvalidArgument
	}
	if category.IsHighRisk() {
		if s.Status != IncidentStatusIsolated || s.IsolatedAt.IsZero() {
			return ErrInvariantViolated
		}
		if !s.NeedsAudit {
			return ErrInvariantViolated
		}
		return nil
	}
	if s.Status != IncidentStatusPending || !s.IsolatedAt.IsZero() {
		return ErrInvariantViolated
	}
	return nil
}

func (s InitialIncidentState) IsolationAge(now time.Time) time.Duration {
	if s.IsolatedAt.IsZero() || now.Before(s.IsolatedAt) {
		return 0
	}
	return now.Sub(s.IsolatedAt)
}

func (i *Incident) ValidateInitialIsolation() error {
	if i == nil {
		return ErrInvalidArgument
	}
	state := InitialIncidentState{
		Status:     i.Status,
		IsolatedAt: i.IsolatedAt,
		NeedsAudit: i.Category.IsHighRisk(),
	}
	return state.Validate(i.Category)
}

// Confirm transitions a pending incident to isolated. Only allowed if not high-risk
// (high-risk starts in isolated) — for non-high-risk it confirms the report.
func (i *Incident) Confirm(by Actor) error {
	if i.Status != IncidentStatusPending {
		return ErrStateTransition
	}
	if i.Category.IsHighRisk() {
		// High-risk incidents start in isolated, this transition is invalid.
		return ErrStateTransition
	}
	i.Status = IncidentStatusIsolated
	i.ConfirmedAt = time.Now().UTC()
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// ForceIsolate transitions a non-high-risk incident from pending_confirmation
// to isolated when the operator determines the incident needs isolation.
func (i *Incident) ForceIsolate(by Actor) error {
	if i.Status != IncidentStatusPending && i.Status != IncidentStatusIsolated {
		return ErrStateTransition
	}
	if i.Status == IncidentStatusIsolated {
		return nil
	}
	i.Status = IncidentStatusIsolated
	i.IsolatedAt = time.Now().UTC()
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// StartRepair transitions an isolated incident to repairing.
func (i *Incident) StartRepair(by Actor) error {
	if i.Status != IncidentStatusIsolated && i.Status != IncidentStatusPending {
		return ErrStateTransition
	}
	i.Status = IncidentStatusRepairing
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// CompleteRepair transitions repairing to pending_reinspect. A high-risk
// incident cannot skip reinspection.
func (i *Incident) CompleteRepair(by Actor) error {
	if i.Status != IncidentStatusRepairing {
		return ErrStateTransition
	}
	i.Status = IncidentStatusReinspect
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// Recover marks the incident as recovered after reinspection. A high-risk
// incident cannot be recovered without a reinspection evidence record, which
// the service layer enforces.
func (i *Incident) Recover(by Actor, hasEvidence bool) error {
	if i.Status != IncidentStatusReinspect && i.Status != IncidentStatusRepairing {
		return ErrStateTransition
	}
	if i.Category.IsHighRisk() && !hasEvidence {
		return ErrInvariantViolated
	}
	if i.Status == IncidentStatusRepairing && i.Category.IsHighRisk() {
		// high-risk must pass through pending_reinspect before recovered
		return ErrStateTransition
	}
	i.Status = IncidentStatusRecovered
	i.RecoveredAt = time.Now().UTC()
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// Scrap is the terminal state. Allowed from any non-terminal state.
func (i *Incident) Scrap(by Actor) error {
	if i.Status == IncidentStatusRecovered || i.Status == IncidentStatusScrapped {
		return ErrStateTransition
	}
	i.Status = IncidentStatusScrapped
	i.ScrappedAt = time.Now().UTC()
	i.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// AddPhoto attaches a photo record to the incident in memory.
func (i *Incident) AddPhoto(p IncidentPhoto) {
	p.ID = NewID()
	p.IncidentID = i.ID
	p.CreatedAt = time.Now().UTC()
	i.Photos = append(i.Photos, p)
	i.UpdatedAt = time.Now().UTC()
}

// IncidentRepository is the persistence contract.
type IncidentRepository interface {
	Create(ctx context.Context, i *Incident) error
	Update(ctx context.Context, i *Incident) error
	Get(ctx context.Context, id ID) (*Incident, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*Incident, error)
	List(ctx context.Context, page Page, sort Sort, filters Filter) ([]*Incident, int64, error)
	ListByEquipment(ctx context.Context, equipmentID ID) ([]*Incident, error)
	ListByStatus(ctx context.Context, status IncidentStatus) ([]*Incident, error)
	Delete(ctx context.Context, id ID) error
}
