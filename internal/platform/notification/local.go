package notification

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

// LocalInboxAdapter is the offline-adapter for notifications. Instead of sending
// real emails/SMS, it writes the notification into an in-memory inbox that the
// operator can poll via API. This satisfies the "本地可验证" requirement.
type LocalInboxAdapter struct {
	mu     sync.Mutex
	inbox  []*domain.RecoveryNotification
	sent   int
	failed int
}

func NewLocalInboxAdapter() *LocalInboxAdapter {
	return &LocalInboxAdapter{
		inbox: make([]*domain.RecoveryNotification, 0),
	}
}

// Send simulates sending by storing in the local inbox. Returns nil on success.
func (a *LocalInboxAdapter) Send(ctx context.Context, n *domain.RecoveryNotification) error {
	if n == nil {
		return fmt.Errorf("notification: nil")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cp := *n
	cp.MarkDelivered()
	a.inbox = append(a.inbox, &cp)
	a.sent++
	_ = time.Now().UTC()
	return nil
}

func (a *LocalInboxAdapter) Inbox() []*domain.RecoveryNotification {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*domain.RecoveryNotification, len(a.inbox))
	for i, n := range a.inbox {
		cp := *n
		out[i] = &cp
	}
	return out
}

func (a *LocalInboxAdapter) Stats() (sent, failed int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sent, a.failed
}

var _ domain.NotificationAdapter = (*LocalInboxAdapter)(nil)
