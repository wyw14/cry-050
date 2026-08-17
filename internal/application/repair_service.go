package application

import (
	"context"
	"errors"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

type RepairService struct {
	deps *Deps
}

func NewRepairService(deps *Deps) *RepairService {
	return &RepairService{deps: deps}
}

func (s *RepairService) Start(ctx context.Context, incidentID domain.ID, actor domain.Actor) (*domain.Repair, error) {
	inc, err := s.deps.Incidents.Get(ctx, incidentID)
	if err != nil {
		return nil, err
	}
	// Existing repair?
	ex, err := s.deps.Repairs.GetByIncident(ctx, incidentID)
	if err == nil && ex != nil {
		return ex, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	rp, err := domain.NewRepair(inc.ID, inc.EquipmentID)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Create(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "repair.start", "repair", rp.ID, inc.KitchenID, "", "")
	timeline(ctx, s.deps, inc.ID, "repair.created", actor.ID, actor.Name, "维修协作已创建")
	return rp, nil
}

type AddStepInput struct {
	RepairID    domain.ID
	Operator    domain.Actor
	Description string
	Duration    time.Duration
}

func (s *RepairService) AddStep(ctx context.Context, in AddStepInput) (*domain.Repair, error) {
	rp, err := s.deps.Repairs.Get(ctx, in.RepairID)
	if err != nil {
		return nil, err
	}
	if err := rp.AddStep(in.Operator, in.Description, in.Duration); err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Update(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, in.Operator, "repair.add_step", "repair", rp.ID, "", "", in.Description)
	return rp, nil
}

type AddPartInput struct {
	RepairID  domain.ID
	PartName  string
	Quantity  int
	UnitPrice float64
	Currency  string
	Actor     domain.Actor
}

func (s *RepairService) AddPart(ctx context.Context, in AddPartInput) (*domain.Repair, error) {
	rp, err := s.deps.Repairs.Get(ctx, in.RepairID)
	if err != nil {
		return nil, err
	}
	if err := rp.AddPart(in.PartName, in.Quantity, in.UnitPrice, in.Currency); err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Update(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, in.Actor, "repair.add_part", "repair", rp.ID, "", "", in.PartName)
	return rp, nil
}

type AddExternalInput struct {
	RepairID      domain.ID
	Provider      string
	ReferenceCode string
	Note          string
	Actor         domain.Actor
}

func (s *RepairService) AddExternal(ctx context.Context, in AddExternalInput) (*domain.Repair, error) {
	rp, err := s.deps.Repairs.Get(ctx, in.RepairID)
	if err != nil {
		return nil, err
	}
	if err := rp.AddExternalRecord(in.Provider, in.ReferenceCode, in.Note); err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Update(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, in.Actor, "repair.add_external", "repair", rp.ID, "", "", in.Provider)
	return rp, nil
}

func (s *RepairService) Complete(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Repair, error) {
	rp, err := s.deps.Repairs.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := rp.Complete(actor); err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Update(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "repair.complete", "repair", rp.ID, "", "in_progress", "completed")
	return rp, nil
}

func (s *RepairService) Cancel(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Repair, error) {
	rp, err := s.deps.Repairs.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := rp.Cancel(actor); err != nil {
		return nil, err
	}
	if err := s.deps.Repairs.Update(ctx, rp); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "repair.cancel", "repair", rp.ID, "", "in_progress", "cancelled")
	return rp, nil
}

func (s *RepairService) Get(ctx context.Context, id domain.ID) (*domain.Repair, error) {
	return s.deps.Repairs.Get(ctx, id)
}

func (s *RepairService) GetByIncident(ctx context.Context, incidentID domain.ID) (*domain.Repair, error) {
	return s.deps.Repairs.GetByIncident(ctx, incidentID)
}

func (s *RepairService) List(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.Repair, int64, error) {
	return s.deps.Repairs.List(ctx, page, sort, filters)
}
