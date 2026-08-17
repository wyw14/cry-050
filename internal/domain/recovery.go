package domain

import (
	"context"
	"time"
)

// ReinspectionEvidence is the evidence record required before a high-risk
// incident can transition to recovered.
type ReinspectionEvidence struct {
	ID            ID
	IncidentID    ID
	EquipmentID   ID
	InspectorID   string
	InspectorName string
	Notes         string
	PhotoPath     string
	Confirmed     bool
	CreatedAt     time.Time
}

// NewReinspectionEvidence creates a new evidence record. The service layer
// is responsible for confirming whether the inspector's role permits it.
func NewReinspectionEvidence(incidentID, equipmentID ID, inspector Actor, notes, photoPath string) (*ReinspectionEvidence, error) {
	if incidentID.IsZero() || equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if notes == "" && photoPath == "" {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &ReinspectionEvidence{
		ID:            NewID(),
		IncidentID:    incidentID,
		EquipmentID:   equipmentID,
		InspectorID:   inspector.ID,
		InspectorName: inspector.Name,
		Notes:         notes,
		PhotoPath:     photoPath,
		Confirmed:     true,
		CreatedAt:     now,
	}, nil
}

// RecoveryNotification is the offline notification for when equipment returns
// to service. Stored locally, never sent to a real provider.
type RecoveryNotification struct {
	ID          ID
	IncidentID  ID
	EquipmentID ID
	KitchenID   ID
	Channel     string // local_inbox, mock_email, mock_sms
	Recipient   string
	Subject     string
	Body        string
	Status      string // queued, delivered, failed
	SentAt      time.Time
	CreatedAt   time.Time
}

// NewRecoveryNotification constructs a notification.
func NewRecoveryNotification(incidentID, equipmentID, kitchenID ID, channel, recipient, subject, body string) (*RecoveryNotification, error) {
	if incidentID.IsZero() || equipmentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if channel == "" {
		channel = "local_inbox"
	}
	if recipient == "" {
		return nil, ErrInvalidArgument
	}
	if subject == "" {
		return nil, ErrInvalidArgument
	}
	return &RecoveryNotification{
		ID:          NewID(),
		IncidentID:  incidentID,
		EquipmentID: equipmentID,
		KitchenID:   kitchenID,
		Channel:     channel,
		Recipient:   recipient,
		Subject:     subject,
		Body:        body,
		Status:      "queued",
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// MarkDelivered marks the notification as delivered.
func (n *RecoveryNotification) MarkDelivered() {
	n.Status = "delivered"
	n.SentAt = time.Now().UTC()
}

// MarkFailed marks the notification as failed.
func (n *RecoveryNotification) MarkFailed() {
	n.Status = "failed"
	n.SentAt = time.Now().UTC()
}

// SuspensionPeriod records the time during which equipment was suspended.
type SuspensionPeriod struct {
	ID          ID
	EquipmentID ID
	IncidentID  ID
	StartedAt   time.Time
	EndedAt     time.Time
	Duration    time.Duration
	CreatedAt   time.Time
}

// NewSuspensionPeriod constructs a suspension period. EndedAt may be zero for
// ongoing suspensions.
func NewSuspensionPeriod(equipmentID, incidentID ID, startedAt time.Time) (*SuspensionPeriod, error) {
	if equipmentID.IsZero() || incidentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if startedAt.IsZero() {
		startedAt = time.Now().UTC()
	}
	return &SuspensionPeriod{
		ID:          NewID(),
		EquipmentID: equipmentID,
		IncidentID:  incidentID,
		StartedAt:   startedAt,
		CreatedAt:   time.Now().UTC(),
	}, nil
}

// Close ends the suspension period.
func (s *SuspensionPeriod) Close(at time.Time) error {
	if !s.EndedAt.IsZero() {
		return ErrStateTransition
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	if at.Before(s.StartedAt) {
		return ErrInvalidArgument
	}
	s.EndedAt = at
	s.Duration = at.Sub(s.StartedAt)
	return nil
}

// AlternativeEquipment is the link between suspended equipment and a substitute.
type AlternativeEquipment struct {
	ID           ID
	IncidentID   ID
	OriginalID   ID
	SubstituteID ID
	Notes        string
	CreatedAt    time.Time
}

func NewAlternativeEquipment(incidentID, originalID, substituteID ID, notes string) (*AlternativeEquipment, error) {
	if incidentID.IsZero() || originalID.IsZero() || substituteID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if originalID == substituteID {
		return nil, ErrInvalidArgument
	}
	return &AlternativeEquipment{
		ID:           NewID(),
		IncidentID:   incidentID,
		OriginalID:   originalID,
		SubstituteID: substituteID,
		Notes:        notes,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// ActivityImpact records how an incident impacted kitchen activity.
type ActivityImpact struct {
	ID           ID
	IncidentID   ID
	ActivityName string
	ImpactType   string // suspended, delayed, cancelled, replaced
	Description  string
	CreatedAt    time.Time
}

func NewActivityImpact(incidentID ID, activity, impactType, description string) (*ActivityImpact, error) {
	if incidentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if activity == "" {
		return nil, ErrInvalidArgument
	}
	switch impactType {
	case "suspended", "delayed", "cancelled", "replaced":
	default:
		return nil, ErrInvalidArgument
	}
	return &ActivityImpact{
		ID:           NewID(),
		IncidentID:   incidentID,
		ActivityName: activity,
		ImpactType:   impactType,
		Description:  description,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

type RecoveryRepository interface {
	CreateEvidence(ctx context.Context, e *ReinspectionEvidence) error
	ListEvidenceByIncident(ctx context.Context, incidentID ID) ([]*ReinspectionEvidence, error)

	CreateNotification(ctx context.Context, n *RecoveryNotification) error
	ListNotificationsByIncident(ctx context.Context, incidentID ID) ([]*RecoveryNotification, error)
	ListPendingNotifications(ctx context.Context) ([]*RecoveryNotification, error)
	UpdateNotification(ctx context.Context, n *RecoveryNotification) error

	CreateSuspension(ctx context.Context, s *SuspensionPeriod) error
	UpdateSuspension(ctx context.Context, s *SuspensionPeriod) error
	ListSuspensionsByEquipment(ctx context.Context, equipmentID ID) ([]*SuspensionPeriod, error)
	FindOpenSuspensionByIncident(ctx context.Context, incidentID ID) (*SuspensionPeriod, error)

	CreateAlternative(ctx context.Context, a *AlternativeEquipment) error
	ListAlternativesByIncident(ctx context.Context, incidentID ID) ([]*AlternativeEquipment, error)

	CreateImpact(ctx context.Context, a *ActivityImpact) error
	ListImpactsByIncident(ctx context.Context, incidentID ID) ([]*ActivityImpact, error)
}
