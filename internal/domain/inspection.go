package domain

import (
	"context"
	"time"
)

// ThresholdValue represents a safety threshold bound for inspections.
type ThresholdValue struct {
	Name string
	Min  float64
	Max  float64
	Unit string
}

// ChecklistItem is one item on an inspection template.
type ChecklistItem struct {
	ID       ID
	Name     string
	Required bool
}

// InspectionTemplate is the template used by inspection tasks.
type InspectionTemplate struct {
	ID         ID
	Name       string
	Items      []ChecklistItem
	Thresholds []ThresholdValue
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// InspectionTask is a planned inspection.
type InspectionTask struct {
	ID          ID
	EquipmentID ID
	KitchenID   ID
	TeamID      ID
	TemplateID  ID
	ScheduledAt time.Time
	DueAt       time.Time
	Status      string // pending, in_progress, completed, overdue, skipped
	AssigneeID  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// InspectionResult is the result of an executed inspection.
type InspectionResult struct {
	ID              ID
	TaskID          ID
	EquipmentID     ID
	InspectedAt     time.Time
	InspectorID     string
	InspectorName   string
	Values          map[string]float64
	Booleans        map[string]bool
	Notes           string
	ThresholdBreach bool
	CreatedAt       time.Time
}

// MaintenancePlan is a recurring maintenance plan for equipment.
type MaintenancePlan struct {
	ID          ID
	EquipmentID ID
	Name        string
	Interval    time.Duration
	NextRunAt   time.Time
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// NewInspectionTemplate constructs a template with the given items and thresholds.
func NewInspectionTemplate(name string, items []ChecklistItem, thresholds []ThresholdValue) (*InspectionTemplate, error) {
	if name == "" {
		return nil, ErrInvalidArgument
	}
	if len(items) == 0 {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	for i := range items {
		if items[i].ID.IsZero() {
			items[i].ID = NewID()
		}
	}
	return &InspectionTemplate{
		ID:         NewID(),
		Name:       name,
		Items:      items,
		Thresholds: thresholds,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

// NewInspectionTask constructs a planned task.
func NewInspectionTask(equipmentID, kitchenID, teamID, templateID ID, scheduledAt, dueAt time.Time, assigneeID string) (*InspectionTask, error) {
	if equipmentID.IsZero() || kitchenID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if dueAt.Before(scheduledAt) {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &InspectionTask{
		ID:          NewID(),
		EquipmentID: equipmentID,
		KitchenID:   kitchenID,
		TeamID:      teamID,
		TemplateID:  templateID,
		ScheduledAt: scheduledAt,
		DueAt:       dueAt,
		Status:      "pending",
		AssigneeID:  assigneeID,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

// Start transitions a pending task to in_progress.
func (t *InspectionTask) Start(by Actor) error {
	if t.Status != "pending" {
		return ErrStateTransition
	}
	t.Status = "in_progress"
	t.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// Complete transitions an in_progress task to completed.
func (t *InspectionTask) Complete(by Actor) error {
	if t.Status != "in_progress" {
		return ErrStateTransition
	}
	t.Status = "completed"
	t.UpdatedAt = time.Now().UTC()
	_ = by
	return nil
}

// MarkOverdue transitions a pending task to overdue.
func (t *InspectionTask) MarkOverdue(now time.Time) error {
	if t.Status != "pending" {
		return nil
	}
	if now.Before(t.DueAt) {
		return ErrInvariantViolated
	}
	t.Status = "overdue"
	t.UpdatedAt = time.Now().UTC()
	return nil
}

// NewInspectionResult constructs a result, checking threshold breaches.
func NewInspectionResult(taskID, equipmentID ID, inspector Actor, values map[string]float64, booleans map[string]bool, notes string, thresholds []ThresholdValue) (*InspectionResult, error) {
	if taskID.IsZero() || equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	breach := false
	for _, th := range thresholds {
		v, ok := values[th.Name]
		if !ok {
			continue
		}
		if v < th.Min || v > th.Max {
			breach = true
		}
	}
	now := time.Now().UTC()
	return &InspectionResult{
		ID:              NewID(),
		TaskID:          taskID,
		EquipmentID:     equipmentID,
		InspectedAt:     now,
		InspectorID:     inspector.ID,
		InspectorName:   inspector.Name,
		Values:          values,
		Booleans:        booleans,
		Notes:           notes,
		ThresholdBreach: breach,
		CreatedAt:       now,
	}, nil
}

// NewMaintenancePlan constructs a plan.
func NewMaintenancePlan(equipmentID ID, name string, interval time.Duration, nextRunAt time.Time) (*MaintenancePlan, error) {
	if equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if name == "" {
		return nil, ErrInvalidArgument
	}
	if interval <= 0 {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &MaintenancePlan{
		ID:          NewID(),
		EquipmentID: equipmentID,
		Name:        name,
		Interval:    interval,
		NextRunAt:   nextRunAt,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

// AdvanceNextRun moves the next-run time forward by one interval.
func (p *MaintenancePlan) AdvanceNextRun() {
	p.NextRunAt = p.NextRunAt.Add(p.Interval)
	p.UpdatedAt = time.Now().UTC()
}

type InspectionRepository interface {
	CreateTemplate(ctx context.Context, t *InspectionTemplate) error
	GetTemplate(ctx context.Context, id ID) (*InspectionTemplate, error)
	ListTemplates(ctx context.Context, page Page) ([]*InspectionTemplate, int64, error)

	CreateTask(ctx context.Context, t *InspectionTask) error
	UpdateTask(ctx context.Context, t *InspectionTask) error
	GetTask(ctx context.Context, id ID) (*InspectionTask, error)
	ListTasks(ctx context.Context, page Page, sort Sort, filters Filter) ([]*InspectionTask, int64, error)
	ListTasksByEquipment(ctx context.Context, equipmentID ID) ([]*InspectionTask, error)

	CreateResult(ctx context.Context, r *InspectionResult) error
	ListResultsByEquipment(ctx context.Context, equipmentID ID) ([]*InspectionResult, error)

	CreatePlan(ctx context.Context, p *MaintenancePlan) error
	UpdatePlan(ctx context.Context, p *MaintenancePlan) error
	ListPlans(ctx context.Context, page Page) ([]*MaintenancePlan, int64, error)
}
