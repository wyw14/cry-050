package domain

import (
	"context"
	"time"
)

// EquipmentProfile is the long-term archive of an equipment, including cost.
type EquipmentProfile struct {
	ID             ID
	EquipmentID    ID
	Manufacturer   string
	ModelNumber    string
	PurchaseDate   time.Time
	PurchasePrice  float64
	Currency       string
	WarrantyExpiry time.Time
	Metadata       map[string]string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewEquipmentProfile(equipmentID ID, manufacturer, model string, purchaseDate time.Time, price float64, currency string, warranty time.Time) (*EquipmentProfile, error) {
	if equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if currency == "" {
		currency = "CNY"
	}
	if price < 0 {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &EquipmentProfile{
		ID:             NewID(),
		EquipmentID:    equipmentID,
		Manufacturer:   manufacturer,
		ModelNumber:    model,
		PurchaseDate:   purchaseDate,
		PurchasePrice:  price,
		Currency:       currency,
		WarrantyExpiry: warranty,
		Metadata:       map[string]string{},
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// MaintenanceCostSummary aggregates the maintenance cost for an equipment.
type MaintenanceCostSummary struct {
	EquipmentID    ID
	TotalPartsCost float64
	TotalRepairs   int64
	FirstRepairAt  time.Time
	LastRepairAt   time.Time
	Currency       string
}

// AuditExportRow is one row of the audit export.
type AuditExportRow struct {
	OccurredAt time.Time
	ActorID    string
	ActorName  string
	ActorRole  string
	Action     string
	Resource   string
	ResourceID string
	KitchenID  string
	Before     string
	After      string
	RequestID  string
}

type ProfileRepository interface {
	Upsert(ctx context.Context, p *EquipmentProfile) error
	Get(ctx context.Context, equipmentID ID) (*EquipmentProfile, error)
	List(ctx context.Context, page Page) ([]*EquipmentProfile, int64, error)

	MaintenanceCost(ctx context.Context, equipmentID ID) (*MaintenanceCostSummary, error)

	AppendAudit(ctx context.Context, e *AuditEntry) error
	ListAudit(ctx context.Context, page Page, sort Sort, filters Filter) ([]*AuditEntry, int64, error)
	ExportAudit(ctx context.Context, filters Filter) ([]*AuditExportRow, error)
}

// NotificationAdapter is the offline-adapter interface for sending notifications.
// Implementations must be local-only (no real network).
type NotificationAdapter interface {
	Send(ctx context.Context, n *RecoveryNotification) error
}

// FileStorageAdapter is the offline-adapter interface for file storage.
type FileStorageAdapter interface {
	Save(ctx context.Context, filename, mimeType string, data []byte) (path string, err error)
	Read(ctx context.Context, path string) ([]byte, error)
	Delete(ctx context.Context, path string) error
}
