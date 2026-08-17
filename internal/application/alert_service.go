package application

import (
	"context"

	"github.com/cry050/community-kitchen/internal/domain"
)

type AlertService struct {
	deps *Deps
}

func NewAlertService(deps *Deps) *AlertService {
	return &AlertService{deps: deps}
}

func (s *AlertService) List(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.Alert, int64, error) {
	return s.deps.Alerts.List(ctx, page, sort, filters)
}

func (s *AlertService) ListByAssignee(ctx context.Context, assignee string) ([]*domain.Alert, error) {
	return s.deps.Alerts.ListByAssignee(ctx, assignee)
}

func (s *AlertService) ListOpen(ctx context.Context) ([]*domain.Alert, error) {
	return s.deps.Alerts.ListOpen(ctx)
}

func (s *AlertService) Acknowledge(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Alert, error) {
	all, _, err := s.deps.Alerts.List(ctx, domain.Page{Limit: 10000}, domain.Sort{}, domain.Filter{})
	if err != nil {
		return nil, err
	}
	for _, x := range all {
		if x.ID == id {
			if err := x.Acknowledge(); err != nil {
				return nil, err
			}
			if err := s.deps.Alerts.Update(ctx, x); err != nil {
				return nil, err
			}
			audit(ctx, s.deps, actor, "ack_alert", "alert", x.ID, x.KitchenID, "open", "acknowledged")
			return x, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *AlertService) Resolve(ctx context.Context, id domain.ID, actor domain.Actor) (*domain.Alert, error) {
	all, _, err := s.deps.Alerts.List(ctx, domain.Page{Limit: 10000}, domain.Sort{}, domain.Filter{})
	if err != nil {
		return nil, err
	}
	for _, x := range all {
		if x.ID == id {
			if err := x.Resolve(); err != nil {
				return nil, err
			}
			if err := s.deps.Alerts.Update(ctx, x); err != nil {
				return nil, err
			}
			audit(ctx, s.deps, actor, "resolve_alert", "alert", x.ID, x.KitchenID, "", "resolved")
			return x, nil
		}
	}
	return nil, domain.ErrNotFound
}
