package application

import (
	"context"

	"github.com/cry050/community-kitchen/internal/domain"
)

type ProfileService struct {
	deps *Deps
}

func NewProfileService(deps *Deps) *ProfileService {
	return &ProfileService{deps: deps}
}

type UpsertProfileInput struct {
	EquipmentID    domain.ID
	Manufacturer   string
	ModelNumber    string
	PurchasePrice  float64
	Currency       string
	WarrantyExpiry string
	Metadata       map[string]string
}

func (s *ProfileService) Upsert(ctx context.Context, in UpsertProfileInput, actor domain.Actor) (*domain.EquipmentProfile, error) {
	if _, err := s.deps.Equipment.Get(ctx, in.EquipmentID); err != nil {
		return nil, err
	}
	existing, err := s.deps.Profiles.Get(ctx, in.EquipmentID)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	var p *domain.EquipmentProfile
	if existing != nil {
		p = existing
		p.Manufacturer = in.Manufacturer
		p.ModelNumber = in.ModelNumber
		p.PurchasePrice = in.PurchasePrice
		if in.Currency != "" {
			p.Currency = in.Currency
		}
		p.Metadata = in.Metadata
	} else {
		p, err = domain.NewEquipmentProfile(in.EquipmentID, in.Manufacturer, in.ModelNumber, zeroTime(), in.PurchasePrice, in.Currency, zeroTime())
		if err != nil {
			return nil, err
		}
		p.Metadata = in.Metadata
	}
	if err := s.deps.Profiles.Upsert(ctx, p); err != nil {
		return nil, err
	}
	audit(ctx, s.deps, actor, "upsert_profile", "equipment_profile", p.ID, "", "", p.Manufacturer)
	return p, nil
}

func (s *ProfileService) Get(ctx context.Context, equipmentID domain.ID) (*domain.EquipmentProfile, error) {
	return s.deps.Profiles.Get(ctx, equipmentID)
}

func (s *ProfileService) List(ctx context.Context, page domain.Page) ([]*domain.EquipmentProfile, int64, error) {
	return s.deps.Profiles.List(ctx, page)
}

func (s *ProfileService) MaintenanceCost(ctx context.Context, equipmentID domain.ID) (*domain.MaintenanceCostSummary, error) {
	return s.deps.Profiles.MaintenanceCost(ctx, equipmentID)
}

func (s *ProfileService) ListAudit(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.AuditEntry, int64, error) {
	return s.deps.Profiles.ListAudit(ctx, page, sort, filters)
}

func (s *ProfileService) ExportAudit(ctx context.Context, filters domain.Filter) ([]*domain.AuditExportRow, error) {
	return s.deps.Profiles.ExportAudit(ctx, filters)
}

// AuditList returns the audit log entries.
func (s *ProfileService) AuditList(ctx context.Context, page domain.Page, sort domain.Sort, filters domain.Filter) ([]*domain.AuditEntry, int64, error) {
	return s.deps.Audits.List(ctx, page, sort, filters)
}
