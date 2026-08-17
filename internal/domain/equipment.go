package domain

import (
	"context"
	"time"
)

// EquipmentStatus represents the operational status of equipment.
type EquipmentStatus string

const (
	EquipmentStatusActive    EquipmentStatus = "active"
	EquipmentStatusIsolated  EquipmentStatus = "isolated"
	EquipmentStatusRepairing EquipmentStatus = "repairing"
	EquipmentStatusStandby   EquipmentStatus = "standby"
	EquipmentStatusScrapped  EquipmentStatus = "scrapped"
)

func (s EquipmentStatus) Valid() bool {
	switch s {
	case EquipmentStatusActive, EquipmentStatusIsolated, EquipmentStatusRepairing, EquipmentStatusStandby, EquipmentStatusScrapped:
		return true
	}
	return false
}

// Equipment represents a single piece of kitchen equipment.
type Equipment struct {
	ID           ID
	KitchenID    ID
	TeamID       ID
	Name         string
	Type         EquipmentType
	SerialNumber string
	RiskLevel    RiskLevel
	Status       EquipmentStatus
	Location     string
	Manufacturer string
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int // optimistic concurrency control
}

// NewEquipment constructs a new equipment record with active status by default.
func NewEquipment(kitchenID ID, teamID ID, name string, t EquipmentType, serial string, risk RiskLevel, location string) (*Equipment, error) {
	if kitchenID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if name == "" {
		return nil, ErrInvalidArgument
	}
	if !t.Valid() {
		return nil, ErrInvalidArgument
	}
	if !risk.Valid() {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &Equipment{
		ID:           NewID(),
		KitchenID:    kitchenID,
		TeamID:       teamID,
		Name:         name,
		Type:         t,
		SerialNumber: serial,
		RiskLevel:    risk,
		Status:       EquipmentStatusActive,
		Location:     location,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}, nil
}

// Update mutates mutable fields. Status transitions go through MarkStatus.
func (e *Equipment) Update(name, location, manufacturer, notes string) error {
	if name == "" {
		return ErrInvalidArgument
	}
	e.Name = name
	e.Location = location
	e.Manufacturer = manufacturer
	e.Notes = notes
	e.UpdatedAt = time.Now().UTC()
	return nil
}

// MarkStatus implements the allowed state machine for equipment status.
// Allowed transitions:
//
//	active    -> isolated (when a high-risk incident triggers it)
//	isolated -> repairing (when maintenance starts)
//	repairing -> standby  (when repair completes; needs reinspection before active)
//	standby  -> active     (after successful reinspection)
//	any      -> scrapped   (terminal)
func (e *Equipment) MarkStatus(target EquipmentStatus) error {
	if !target.Valid() {
		return ErrInvalidArgument
	}
	if e.Status == target {
		return nil
	}
	if e.Status == EquipmentStatusScrapped {
		return ErrStateTransition
	}
	if !(EquipmentTransitionPolicy{From: e.Status, To: target}).Allowed() {
		return ErrStateTransition
	}
	e.Status = target
	e.UpdatedAt = time.Now().UTC()
	return nil
}

type EquipmentTransitionPolicy struct {
	From EquipmentStatus
	To   EquipmentStatus
}

func (p EquipmentTransitionPolicy) Allowed() bool {
	if p.To == EquipmentStatusScrapped {
		return p.From != EquipmentStatusScrapped
	}
	switch p.From {
	case EquipmentStatusActive:
		return p.To == EquipmentStatusIsolated
	case EquipmentStatusIsolated:
		return p.To == EquipmentStatusRepairing
	case EquipmentStatusRepairing:
		return p.To == EquipmentStatusStandby || p.To == EquipmentStatusIsolated
	case EquipmentStatusStandby:
		return p.To == EquipmentStatusActive || p.To == EquipmentStatusRepairing
	default:
		return false
	}
}

func (p EquipmentTransitionPolicy) RequiresInspection() bool {
	return p.To == EquipmentStatusActive && p.From == EquipmentStatusStandby
}

func (p EquipmentTransitionPolicy) IsSafetyDowngrade() bool {
	return p.From == EquipmentStatusActive && p.To == EquipmentStatusIsolated
}

func EquipmentStatusPath(from, to EquipmentStatus) []EquipmentStatus {
	if from == to {
		return []EquipmentStatus{from}
	}
	if !(EquipmentTransitionPolicy{From: from, To: to}).Allowed() {
		return nil
	}
	return []EquipmentStatus{from, to}
}

// IsAvailableForUse reports whether equipment is currently usable.
func (e *Equipment) IsAvailableForUse() bool {
	return e.Status == EquipmentStatusActive
}

// EquipmentRepository is the persistence contract for equipment.
type EquipmentRepository interface {
	Create(ctx context.Context, e *Equipment) error
	Update(ctx context.Context, e *Equipment) error
	Get(ctx context.Context, id ID) (*Equipment, error)
	List(ctx context.Context, page Page, sort Sort, filters Filter) ([]*Equipment, int64, error)
	Delete(ctx context.Context, id ID) error
	ListByKitchen(ctx context.Context, kitchenID ID) ([]*Equipment, error)
	ListByStatus(ctx context.Context, status EquipmentStatus) ([]*Equipment, error)
}
