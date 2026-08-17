package domain

import (
	"context"
	"time"
)

// AuditEntry represents one audit log row.
type AuditEntry struct {
	ID         ID
	ActorID    string
	ActorName  string
	ActorRole  string
	Action     string
	Resource   string
	ResourceID ID
	KitchenID  ID
	Before     string
	After      string
	OccurredAt time.Time
	RequestID  string
	CreatedAt  time.Time
}

func NewAuditEntry(actor Actor, action, resource string, resourceID, kitchenID ID, before, after string, requestID string) (*AuditEntry, error) {
	if action == "" {
		return nil, ErrInvalidArgument
	}
	if resource == "" {
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &AuditEntry{
		ID:         NewID(),
		ActorID:    actor.ID,
		ActorName:  actor.Name,
		ActorRole:  actor.Role,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		KitchenID:  kitchenID,
		Before:     before,
		After:      after,
		OccurredAt: now,
		RequestID:  requestID,
		CreatedAt:  now,
	}, nil
}

type AuditRepository interface {
	Append(ctx context.Context, e *AuditEntry) error
	List(ctx context.Context, page Page, sort Sort, filters Filter) ([]*AuditEntry, int64, error)
	ListByResource(ctx context.Context, resource string, resourceID ID) ([]*AuditEntry, error)
}

// Alert is a risk alert, e.g. overdue or high-risk incident.
type Alert struct {
	ID         ID
	Type       string // high_risk, overdue, threshold_breach, personal_todo
	Severity   string // info, warning, critical
	Resource   string
	ResourceID ID
	KitchenID  ID
	AssignedTo string
	Message    string
	Status     string // open, acknowledged, resolved
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewAlert(alertType, severity, resource string, resourceID, kitchenID ID, assignedTo, message string) (*Alert, error) {
	if alertType == "" || severity == "" || resource == "" {
		return nil, ErrInvalidArgument
	}
	switch severity {
	case "info", "warning", "critical":
	default:
		return nil, ErrInvalidArgument
	}
	now := time.Now().UTC()
	return &Alert{
		ID:         NewID(),
		Type:       alertType,
		Severity:   severity,
		Resource:   resource,
		ResourceID: resourceID,
		KitchenID:  kitchenID,
		AssignedTo: assignedTo,
		Message:    message,
		Status:     "open",
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (a *Alert) Acknowledge() error {
	if a.Status != "open" {
		return ErrStateTransition
	}
	a.Status = "acknowledged"
	a.UpdatedAt = time.Now().UTC()
	return nil
}

func (a *Alert) Resolve() error {
	if a.Status == "resolved" {
		return nil
	}
	a.Status = "resolved"
	a.UpdatedAt = time.Now().UTC()
	return nil
}

type AlertRepository interface {
	Create(ctx context.Context, a *Alert) error
	Update(ctx context.Context, a *Alert) error
	List(ctx context.Context, page Page, sort Sort, filters Filter) ([]*Alert, int64, error)
	ListByAssignee(ctx context.Context, assignee string) ([]*Alert, error)
	ListOpen(ctx context.Context) ([]*Alert, error)
	Delete(ctx context.Context, id ID) error
}

// EventTimelineEntry is a chronological entry describing one event in an incident.
type EventTimelineEntry struct {
	ID         ID
	IncidentID ID
	OccurredAt time.Time
	EventType  string
	ActorID    string
	ActorName  string
	Summary    string
	CreatedAt  time.Time
}

func NewEventTimelineEntry(incidentID ID, occurredAt time.Time, eventType, actorID, actorName, summary string) (*EventTimelineEntry, error) {
	if incidentID.IsZero() {
		return nil, ErrInvalidArgument
	}
	if eventType == "" {
		return nil, ErrInvalidArgument
	}
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	return &EventTimelineEntry{
		ID:         NewID(),
		IncidentID: incidentID,
		OccurredAt: occurredAt,
		EventType:  eventType,
		ActorID:    actorID,
		ActorName:  actorName,
		Summary:    summary,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

type TimelineRepository interface {
	Append(ctx context.Context, e *EventTimelineEntry) error
	ListByIncident(ctx context.Context, incidentID ID) ([]*EventTimelineEntry, error)
}
