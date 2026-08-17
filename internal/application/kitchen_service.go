package application

import (
	"context"
	"errors"

	"github.com/cry050/community-kitchen/internal/domain"
	"go.uber.org/zap"
)

type KitchenService struct {
	deps *Deps
}

func NewKitchenService(deps *Deps) *KitchenService {
	return &KitchenService{deps: deps}
}

type CreateKitchenInput struct {
	Name        string
	Address     string
	ManagerName string
}

func (s *KitchenService) Create(ctx context.Context, in CreateKitchenInput, actor domain.Actor) (*domain.Kitchen, error) {
	k, err := domain.NewKitchen(in.Name, in.Address, in.ManagerName)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Kitchens.CreateKitchen(ctx, k); err != nil {
		if errors.Is(err, domain.ErrDuplicate) {
			return nil, domain.ErrConflict
		}
		s.deps.Logger.Error("create kitchen", zap.Error(err))
		return nil, err
	}
	audit(ctx, s.deps, actor, "create", "kitchen", k.ID, k.ID, "", k.Name)
	return k, nil
}

func (s *KitchenService) Update(ctx context.Context, id domain.ID, in CreateKitchenInput, actor domain.Actor) (*domain.Kitchen, error) {
	k, err := s.deps.Kitchens.GetKitchen(ctx, id)
	if err != nil {
		return nil, err
	}
	before := k.Name
	if err := k.Update(in.Name, in.Address, in.ManagerName); err != nil {
		return nil, err
	}
	if err := s.deps.Kitchens.UpdateKitchen(ctx, k); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "update", "kitchen", k.ID, k.ID, before, k.Name)
	return k, nil
}

func (s *KitchenService) Get(ctx context.Context, id domain.ID) (*domain.Kitchen, error) {
	return s.deps.Kitchens.GetKitchen(ctx, id)
}

func (s *KitchenService) List(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.Kitchen, int64, error) {
	return s.deps.Kitchens.ListKitchens(ctx, page, sort, filters)
}

func (s *KitchenService) Delete(ctx context.Context, id domain.ID, actor domain.Actor) error {
	if _, err := s.deps.Kitchens.GetKitchen(ctx, id); err != nil {
		return err
	}
	if err := s.deps.Kitchens.DeleteKitchen(ctx, id); err != nil {
		return err
	}
	audit(ctx, s.deps, actor, "delete", "kitchen", id, id, "", "")
	return nil
}

type CreateTeamInput struct {
	KitchenID  domain.ID
	Name       string
	LeaderName string
	Phone      string
}

func (s *KitchenService) CreateTeam(ctx context.Context, in CreateTeamInput, actor domain.Actor) (*domain.ResponsibleTeam, error) {
	if _, err := s.deps.Kitchens.GetKitchen(ctx, in.KitchenID); err != nil {
		return nil, err
	}
	t, err := domain.NewResponsibleTeam(in.KitchenID, in.Name, in.LeaderName, in.Phone)
	if err != nil {
		return nil, err
	}
	if err := s.deps.Kitchens.CreateTeam(ctx, t); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "create", "team", t.ID, t.KitchenID, "", t.Name)
	return t, nil
}

func (s *KitchenService) ListTeams(ctx context.Context, kitchenID domain.ID) ([]*domain.ResponsibleTeam, error) {
	return s.deps.Kitchens.ListTeamsByKitchen(ctx, kitchenID)
}
