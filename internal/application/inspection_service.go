package application

import (
	"context"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

type InspectionService struct {
	deps *Deps
}

func NewInspectionService(deps *Deps) *InspectionService {
	return &InspectionService{deps: deps}
}

type CreateTemplateInput struct {
	Name       string
	Items      []domain.ChecklistItem
	Thresholds []domain.ThresholdValue
}

func (s *InspectionService) CreateTemplate(ctx context.Context, in CreateTemplateInput, actor domain.Actor) (*domain.InspectionTemplate, error) {
	t, err := domain.NewInspectionTemplate(in.Name, in.Items, in.Thresholds)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.CreateTemplate(ctx, t); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "create_template", "inspection_template", t.ID, "", "", t.Name)
	return t, nil
}

func (s *InspectionService) GetTemplate(ctx context.Context, id domain.ID) (*domain.InspectionTemplate, error) {
	return s.deps.Inspections.GetTemplate(ctx, id)
}

func (s *InspectionService) ListTemplates(ctx context.Context, page domain.Page) ([]*domain.InspectionTemplate, int64, error) {
	return s.deps.Inspections.ListTemplates(ctx, page)
}

type CreateTaskInput struct {
	EquipmentID domain.ID
	TeamID      domain.ID
	TemplateID  domain.ID
	ScheduledAt time.Time
	DueAt       time.Time
	AssigneeID  string
}

func (s *InspectionService) CreateTask(ctx context.Context, in CreateTaskInput, actor domain.Actor) (*domain.InspectionTask, error) {
	eq, err := s.deps.Equipment.Get(ctx, in.EquipmentID)
	if err != nil {
		return nil, err
	}
	if in.TemplateID.IsZero() {
		return nil, domain.ErrInvalidArgument
	}
	t, err := domain.NewInspectionTask(in.EquipmentID, eq.KitchenID, in.TeamID, in.TemplateID, in.ScheduledAt, in.DueAt, in.AssigneeID)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.CreateTask(ctx, t); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "create_task", "inspection_task", t.ID, t.KitchenID, "", t.ID.String())
	return t, nil
}

func (s *InspectionService) ListTasks(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.InspectionTask, int64, error) {
	return s.deps.Inspections.ListTasks(ctx, page, sort, filters)
}

func (s *InspectionService) StartTask(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.InspectionTask, error) {
	t, err := s.deps.Inspections.GetTask(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := t.Start(actor); err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.UpdateTask(ctx, t); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "start_task", "inspection_task", t.ID, t.KitchenID, "pending", "in_progress")
	return t, nil
}

type SubmitResultInput struct {
	TaskID     domain.ID
	Values     map[string]float64
	Booleans   map[string]bool
	Notes      string
	Thresholds []domain.ThresholdValue
}

// SubmitResult records an inspection result. If a threshold breach is detected,
// the service raises a warning alert and creates an incident for the equipment
// if one doesn't already exist for the same day.
func (s *InspectionService) SubmitResult(ctx context.Context, in SubmitResultInput, actor domain.Actor) (*domain.InspectionResult, error) {
	t, err := s.deps.Inspections.GetTask(ctx, in.TaskID)
	if err != nil {
		return nil, err
	}
	if t.Status != "in_progress" && t.Status != "pending" {
		return nil, domain.ErrStateTransition
	}
	res, err := domain.NewInspectionResult(t.ID, t.EquipmentID, actor, in.Values, in.Booleans, in.Notes, in.Thresholds)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.CreateResult(ctx, res); err != nil {
		return nil, err
	}
	if err := t.Complete(actor); err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.UpdateTask(ctx, t); err != nil {
		return nil, err
	}
	if res.ThresholdBreach {
		alert(ctx, s.deps, "threshold_breach", "warning", "equipment", t.EquipmentID, t.KitchenID, t.AssigneeID, "巡检阈值越限")
	}
	audit(ctx, s.deps, actor, "submit_result", "inspection_result", res.ID, t.KitchenID, "", res.Notes)
	return res, nil
}

func (s *InspectionService) ListResults(ctx context.Context, equipmentID domain.ID) ([]*domain.InspectionResult, error) {
	return s.deps.Inspections.ListResultsByEquipment(ctx, equipmentID)
}

// CreatePlan creates a maintenance plan.
func (s *InspectionService) CreatePlan(ctx context.Context, equipmentID domain.ID, name string, interval time.Duration, nextRunAt time.Time, actor domain.Actor) (*domain.MaintenancePlan, error) {
	p, err := domain.NewMaintenancePlan(equipmentID, name, interval, nextRunAt)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Inspections.CreatePlan(ctx, p); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "create_plan", "maintenance_plan", p.ID, "", "", p.Name)
	return p, nil
}

func (s *InspectionService) ListPlans(ctx context.Context, page domain.Page) ([]*domain.MaintenancePlan, int64, error) {
	return s.deps.Inspections.ListPlans(ctx, page)
}

// MarkOverdue transitions pending tasks past their due date to overdue.
func (s *InspectionService) MarkOverdue(ctx context.Context, now time.Time) error {
	if err := requireActiveContext(ctx); err != nil {
		return err
	}
	page := domain.Page{Limit: 200}
	tasks, _, err := s.deps.Inspections.ListTasks(ctx, page, domain.Sort{}, domain.Filter{"status": "pending"})
	if err != nil {
		return err
	}
	for index, t := range tasks {
		if err := taskLoopContext(ctx, index); err != nil {
			return err
		}
		if now.Before(t.DueAt) {
			continue
		}
		if err := t.MarkOverdue(now); err != nil {
			continue
		}
		if err := taskWriteContext(ctx, t.ID); err != nil {
			return err
		}
		if err := s.deps.Inspections.UpdateTask(ctx, t); err != nil {
			return err
		}
		if err := alertWriteContext(ctx, t.ID); err != nil {
			return err
		}
		alert(ctx, s.deps, "overdue", "warning", "inspection_task", t.ID, t.KitchenID, t.AssigneeID, "巡检任务逾期")
		if err := auditWriteContext(ctx, t.ID); err != nil {
			return err
		}
	}
	return shouldStopOverdueRun(ctx, len(tasks))
}
