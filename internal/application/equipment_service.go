package application

import (
	"context"
	"errors"

	"github.com/cry050/community-kitchen/internal/domain"
	"go.uber.org/zap"
)

type EquipmentService struct {
	deps *Deps
}

func NewEquipmentService(deps *Deps) *EquipmentService {
	return &EquipmentService{deps: deps}
}

type CreateEquipmentInput struct {
	KitchenID    domain.ID
	TeamID       domain.ID
	Name         string
	Type         domain.EquipmentType
	SerialNumber string
	RiskLevel    domain.RiskLevel
	Location     string
	Manufacturer string
	Notes        string
}

func (s *EquipmentService) Create(ctx context.Context, in CreateEquipmentInput, actor domain.Actor) (*domain.Equipment, error) {
	if _, err := s.deps.Kitchens.GetKitchen(ctx, in.KitchenID); err != nil {
		return nil, err
	}
	e, err := domain.NewEquipment(in.KitchenID, in.TeamID, in.Name, in.Type, in.SerialNumber, in.RiskLevel, in.Location)
	if err != nil {
		return nil, err
	}
	e.Manufacturer = in.Manufacturer
	e.Notes = in.Notes
	if err := s.deps.Equipment.Create(ctx, e); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			return nil, domain.ErrConflict
		}
		s.deps.Logger.Error("create equipment", zap.Error(err))
		return nil, err
	}
	audit(ctx, s.deps, actor, "create", "equipment", e.ID, e.KitchenID, "", e.Name)
	return e, nil
}

type UpdateEquipmentInput struct {
	Name         string
	Location     string
	Manufacturer string
	Notes        string
}

func (s *EquipmentService) Update(ctx context.Context, id domain.ID, in UpdateEquipmentInput, actor domain.Actor) (*domain.Equipment, error) {
	e, err := s.deps.Equipment.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	before := e.Name
	if err := e.Update(in.Name, in.Location, in.Manufacturer, in.Notes); err != nil {
		return nil, err
	}
	if err := s.deps.Equipment.Update(ctx, e); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "update", "equipment", e.ID, e.KitchenID, before, e.Name)
	return e, nil
}

func (s *EquipmentService) Get(ctx context.Context, id domain.ID) (*domain.Equipment, error) {
	return s.deps.Equipment.Get(ctx, id)
}

func (s *EquipmentService) List(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.Equipment, int64, error) {
	return s.deps.Equipment.List(ctx, page, sort, filters)
}

func (s *EquipmentService) ListByKitchen(ctx context.Context, kitchenID domain.ID) ([]*domain.Equipment, error) {
	return s.deps.Equipment.ListByKitchen(ctx, kitchenID)
}

func (s *EquipmentService) ListByStatus(ctx context.Context, status domain.EquipmentStatus) ([]*domain.Equipment, error) {
	return s.deps.Equipment.ListByStatus(ctx, status)
}

func (s *EquipmentService) Delete(ctx context.Context, id domain.ID, actor domain.Actor) error {
	if _, err := s.deps.Equipment.Get(ctx, id); err != nil {
		return err
	}
	if err := s.deps.Equipment.Delete(ctx, id); err != nil {
		return err
	}
	audit(ctx, s.deps, actor, "delete", "equipment", id, "", "", "")
	return nil
}
