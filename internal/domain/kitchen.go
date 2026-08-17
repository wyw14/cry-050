package domain

import (
	"context"
	"time"
)

// Kitchen represents a shared community kitchen location.
type Kitchen struct {
	ID          ID
	Name        string
	Address     string
	ManagerName string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Version     int
}

// NewKitchen constructs a kitchen and validates invariants.
func NewKitchen(name, address, manager string) (*Kitchen, error) {
	if name == "" {
		return nil, ErrInvalidArgument
	}
	if len(name) > 100 {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &Kitchen{
		ID:          NewID(),
		Name:        name,
		Address:     address,
		ManagerName: manager,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}, nil
}

// Update mutates the mutable fields and refreshes UpdatedAt.
func (k *Kitchen) Update(name, address, manager string) error {
	if name == "" {
		return ErrInvalidArgument
	}
	if len(name) > 100 {
		return ErrInvalidArgument
	}
	k.Name = name
	k.Address = address
	k.ManagerName = manager
	k.UpdatedAt = time.Now().UTC()
	return nil
}

// ResponsibleTeam models the team responsible for a kitchen/equipment.
type ResponsibleTeam struct {
	ID         ID
	KitchenID  ID
	Name       string
	LeaderName string
	Phone      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Version    int
}

func NewResponsibleTeam(kitchenID ID, name, leader, phone string) (*ResponsibleTeam, error) {
	if kitchenID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if name == "" {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &ResponsibleTeam{
		ID:         NewID(),
		KitchenID:  kitchenID,
		Name:       name,
		LeaderName: leader,
		Phone:      phone,
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}, nil
}

// KitchenRepository is the persistence contract for kitchens and teams.
type KitchenRepository interface {
	CreateKitchen(ctx context.Context, k *Kitchen) error
	UpdateKitchen(ctx context.Context, k *Kitchen) error
	GetKitchen(ctx context.Context, id ID) (*Kitchen, error)
	ListKitchens(ctx context.Context, page Page, sort Sort, filters Filter) ([]*Kitchen, int64, error)
	DeleteKitchen(ctx context.Context, id ID) error

	CreateTeam(ctx context.Context, t *ResponsibleTeam) error
	GetTeam(ctx context.Context, id ID) (*ResponsibleTeam, error)
	ListTeamsByKitchen(ctx context.Context, kitchenID ID) ([]*ResponsibleTeam, error)
}
