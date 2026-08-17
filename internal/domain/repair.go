package domain

import (
	"context"
	"time"
)

// RepairStep is one step in a repair collaboration.
type RepairStep struct {
	ID           ID
	RepairID     ID
	OrderIndex   int
	OperatorID   string
	OperatorName string
	Description  string
	Duration     time.Duration
	PerformedAt  time.Time
	CreatedAt    time.Time
}

// PartConsumption is one part consumed during a repair.
type PartConsumption struct {
	ID         ID
	RepairID   ID
	PartName   string
	Quantity   int
	UnitPrice  float64
	Currency   string
	ConsumedAt time.Time
	CreatedAt  time.Time
}

// ExternalServicePlaceholder is a placeholder for an external service record
// that the offline adapter fills in. It is stored but the system never makes
// real external calls.
type ExternalServicePlaceholder struct {
	ID            ID
	RepairID      ID
	Provider      string
	ReferenceCode string
	Note          string
	OccurredAt    time.Time
	CreatedAt     time.Time
}

// Repair represents the collaboration record for repairing an incident.
type Repair struct {
	ID          ID
	IncidentID  ID
	EquipmentID ID
	StartedAt   time.Time
	CompletedAt time.Time
	Status      string // in_progress, completed, cancelled
	Steps       []RepairStep
	Parts       []PartConsumption
	External    []ExternalServicePlaceholder
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// NewRepair constructs a new repair record for an incident.
func NewRepair(incidentID, equipmentID ID) (*Repair, error) {
	if incidentID.IsZero() || equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &Repair{
		ID:          NewID(),
		IncidentID:  incidentID,
		EquipmentID: equipmentID,
		StartedAt:   now,
		Status:      "in_progress",
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

// AddStep appends a repair step with the next order index.
func (r *Repair) AddStep(operator Actor, description string, duration time.Duration) error {
	if r.Status != "in_progress" {
		return ErrStateTransition
	}
	if description == "" {
		return ErrInvalidArgument
	}
	if duration < 0 {
		return ErrInvalidArgument
	}
	step := RepairStep{
		ID:           NewID(),
		RepairID:     r.ID,
		OrderIndex:   len(r.Steps) + 1,
		OperatorID:   operator.ID,
		OperatorName: operator.Name,
		Description:  description,
		Duration:     duration,
		PerformedAt:  time.Now().UTC(),
		CreatedAt:    time.Now().UTC(),
	}
	r.Steps = append(r.Steps, step)
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// AddPart records a part consumption.
func (r *Repair) AddPart(name string, qty int, price float64, currency string) error {
	if r.Status != "in_progress" {
		return ErrStateTransition
	}
	if name == "" {
		return ErrInvalidArgument
	}
	if qty <= 0 {
		return ErrInvalidArgument
	}
	if price < 0 {
		return ErrInvalidArgument
	}
	if currency == "" {
		currency = "CNY"
	}
	r.Parts = append(r.Parts, PartConsumption{
		ID:         NewID(),
		RepairID:   r.ID,
		PartName:   name,
		Quantity:   qty,
		UnitPrice:  price,
		Currency:   currency,
		ConsumedAt: time.Now().UTC(),
		CreatedAt:  time.Now().UTC(),
	})
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// AddExternalRecord records an external service placeholder. The system never
// makes external calls; this is the offline adapter's slot.
func (r *Repair) AddExternalRecord(provider, reference, note string) error {
	if r.Status != "in_progress" {
		return ErrStateTransition
	}
	if provider == "" {
		return ErrInvalidArgument
	}
	r.External = append(r.External, ExternalServicePlaceholder{
		ID:            NewID(),
		RepairID:      r.ID,
		Provider:      provider,
		ReferenceCode: reference,
		Note:          note,
		OccurredAt:    time.Now().UTC(),
		CreatedAt:     time.Now().UTC(),
	})
	r.UpdatedAt = time.Now().UTC()
	return nil
}

// Complete transitions a repair to completed state.
func (r *Repair) Complete(by Actor) error {
	if r.Status != "in_progress" {
		return ErrStateTransition
	}
	r.Status = "completed"
	r.CompletedAt = time.Now().UTC()
	r.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// Cancel transitions a repair to cancelled state.
func (r *Repair) Cancel(by Actor) error {
	if r.Status != "in_progress" {
		return ErrStateTransition
	}
	r.Status = "cancelled"
	r.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// TotalPartsCost returns the total cost of consumed parts.
func (r *Repair) TotalPartsCost() float64 {
	total := 0.0
	for _, p := range r.Parts {
		total += p.UnitPrice * float64(p.Quantity)
	}
	return total
}

type RepairRepository interface {
	Create(ctx context.Context, r *Repair) error
	Update(ctx context.Context, r *Repair) error
	Get(ctx context.Context, id ID) (*Repair, error)
	GetByIncident(ctx context.Context, incidentID ID) (*Repair, error)
	List(ctx context.Context, page Page, sort Sort, filters Filter) ([]*Repair, int64, error)
	Delete(ctx context.Context, id ID) error
}
