package application

import (
	"context"

	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/cry050/community-kitchen/internal/platform/notification"
	"github.com/cry050/community-kitchen/internal/platform/storage"
	"github.com/cry050/community-kitchen/internal/repository"
	"go.uber.org/zap"
)

// Deps bundles all the dependencies the service layer needs.
type Deps struct {
	Logger        *zap.Logger
	Clock         domain.Clock
	Kitchens      domain.KitchenRepository
	Equipment     domain.EquipmentRepository
	Incidents     domain.IncidentRepository
	Repairs       domain.RepairRepository
	Inspections   domain.InspectionRepository
	Recovery      domain.RecoveryRepository
	Audits        domain.AuditRepository
	Alerts        domain.AlertRepository
	Timeline      domain.TimelineRepository
	Profiles      domain.ProfileRepository
	Files         *storage.LocalFileStorage
	Notifications domain.NotificationAdapter
	InboxAdapter  *notification.LocalInboxAdapter
}

// New returns a Deps backed entirely by in-memory implementations — used by
// the dev server and tests.
func NewInMemoryDeps(logger *zap.Logger) *Deps {
	store := repository.NewMemoryStore()
	inbox := notification.NewLocalInboxAdapter()
	files, _ := storage.NewLocalFileStorage("./var/attachments", 10*1024*1024, []string{"image/jpeg", "image/png", "image/webp", "application/pdf"})
	return &Deps{
		Logger:        logger,
		Clock:         domain.SystemClock{},
		Kitchens:      repository.NewMemoryKitchenRepository(store),
		Equipment:     repository.NewMemoryEquipmentRepository(store),
		Incidents:     repository.NewMemoryIncidentRepository(store),
		Repairs:       repository.NewMemoryRepairRepository(store),
		Inspections:   repository.NewMemoryInspectionRepository(store),
		Recovery:      repository.NewMemoryRecoveryRepository(store),
		Audits:        repository.NewMemoryAuditRepository(store),
		Alerts:        repository.NewMemoryAlertRepository(store),
		Timeline:      repository.NewMemoryTimelineRepository(store),
		Profiles:      repository.NewMemoryProfileRepository(store),
		Files:         files,
		Notifications: inbox,
		InboxAdapter:  inbox,
	}
}

// Services bundles the application service implementations.
type Services struct {
	Kitchen    *KitchenService
	Equipment  *EquipmentService
	Incident   *IncidentService
	Repair     *RepairService
	Inspection *InspectionService
	Recovery   *RecoveryService
	Alert      *AlertService
	Profile    *ProfileService
}

func NewServices(deps *Deps) *Services {
	return &Services{
		Kitchen:    NewKitchenService(deps),
		Equipment:  NewEquipmentService(deps),
		Incident:   NewIncidentService(deps),
		Repair:     NewRepairService(deps),
		Inspection: NewInspectionService(deps),
		Recovery:   NewRecoveryService(deps),
		Alert:      NewAlertService(deps),
		Profile:    NewProfileService(deps),
	}
}

// helper that writes an audit entry.
func audit(ctx context.Context, deps *Deps, actor domain.Actor, action, resource string, resourceID, kitchenID domain.ID, before, after string) {
	entry, err := domain.NewAuditEntry(actor, action, resource, resourceID, kitchenID, before, after, domain.RequestIDFromContext(ctx))
	if err != nil {
		deps.Logger.Warn("audit entry invalid", zap.Error(err))
		return
	}
	if err := deps.Audits.Append(ctx, entry); err != nil {
		deps.Logger.Warn("audit append failed", zap.Error(err))
	}
}

func timeline(ctx context.Context, deps *Deps, incidentID domain.ID, eventType, actorID, actorName, summary string) {
	entry, err := domain.NewEventTimelineEntry(incidentID, deps.Clock.Now(), eventType, actorID, actorName, summary)
	if err != nil {
		deps.Logger.Warn("timeline entry invalid", zap.Error(err))
		return
	}
	if err := deps.Timeline.Append(ctx, entry); err != nil {
		deps.Logger.Warn("timeline append failed", zap.Error(err))
	}
}

func alert(ctx context.Context, deps *Deps, alertType, severity, resource string, resourceID, kitchenID domain.ID, assignedTo, message string) {
	a, err := domain.NewAlert(alertType, severity, resource, resourceID, kitchenID, assignedTo, message)
	if err != nil {
		deps.Logger.Warn("alert invalid", zap.Error(err))
		return
	}
	if err := deps.Alerts.Create(ctx, a); err != nil {
		deps.Logger.Warn("alert create failed", zap.Error(err))
	}
}
