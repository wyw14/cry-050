package application

import (
	"context"
	"testing"

	"github.com/cry050/community-kitchen/internal/domain"
	"go.uber.org/zap"
)

func TestRecoveryInboxSnapshotsCannotBeMutatedThroughSendOrReads(t *testing.T) {
	deps := NewInMemoryDeps(zap.NewNop())
	service := NewRecoveryService(deps)
	n, err := domain.NewRecoveryNotification("incident-1", "equipment-1", "kitchen-1", "local_inbox", "值班经理", "设备恢复", "可以重新投入使用")
	if err != nil {
		t.Fatal(err)
	}
	if err := deps.Notifications.Send(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	n.Subject, n.Body = "伪造主题", "覆盖原通知"
	first := service.ListInbox(context.Background())
	if len(first) != 1 {
		t.Fatalf("inbox size = %d", len(first))
	}
	if first[0].Subject != "设备恢复" || first[0].Body != "可以重新投入使用" {
		t.Fatalf("send alias: %#v", first[0])
	}
	first[0].Recipient, first[0].Status = "attacker", "failed"
	second := service.ListInbox(context.Background())
	if second[0].Recipient != "值班经理" || second[0].Status != "delivered" {
		t.Fatalf("read alias: %#v", second[0])
	}
}
