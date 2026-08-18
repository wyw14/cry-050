package notification

import (
	"strings"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

// notificationSnapshot is the adapter-owned representation of a delivered
// message. Keeping it private prevents callers from retaining mutable domain
// pointers in the inbox.
type notificationSnapshot struct {
	id          domain.ID
	incidentID  domain.ID
	equipmentID domain.ID
	kitchenID   domain.ID
	channel     string
	recipient   string
	subject     string
	body        string
	status      string
	sentAt      time.Time
	createdAt   time.Time
}

func captureNotification(n *domain.RecoveryNotification) notificationSnapshot {
	return notificationSnapshot{
		id: n.ID, incidentID: n.IncidentID, equipmentID: n.EquipmentID,
		kitchenID: n.KitchenID, channel: strings.Clone(n.Channel),
		recipient: strings.Clone(n.Recipient), subject: strings.Clone(n.Subject),
		body: strings.Clone(n.Body), status: strings.Clone(n.Status),
		sentAt: n.SentAt, createdAt: n.CreatedAt,
	}
}

func (s notificationSnapshot) domainCopy() *domain.RecoveryNotification {
	return &domain.RecoveryNotification{
		ID: s.id, IncidentID: s.incidentID, EquipmentID: s.equipmentID,
		KitchenID: s.kitchenID, Channel: strings.Clone(s.channel),
		Recipient: strings.Clone(s.recipient), Subject: strings.Clone(s.subject),
		Body: strings.Clone(s.body), Status: strings.Clone(s.status),
		SentAt: s.sentAt, CreatedAt: s.createdAt,
	}
}

func cloneSnapshots(in []notificationSnapshot) []*domain.RecoveryNotification {
	out := make([]*domain.RecoveryNotification, 0, len(in))
	for _, item := range in {
		out = append(out, item.domainCopy())
	}
	return out
}
