package application

import (
	"context"
	"fmt"

	"github.com/cry050/community-kitchen/internal/domain"
)

// requireActiveContext is deliberately used at operation boundaries instead of
// relying on every in-memory adapter to notice cancellation on its own.
func requireActiveContext(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("operation context: %w", domain.ErrInvalidArgument)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

func taskLoopContext(ctx context.Context, index int) error {
	if err := requireActiveContext(ctx); err != nil {
		return fmt.Errorf("inspection task %d: %w", index, err)
	}
	return nil
}

func taskWriteContext(ctx context.Context, taskID domain.ID) error {
	if err := requireActiveContext(ctx); err != nil {
		return fmt.Errorf("inspection task %s write: %w", taskID, err)
	}
	return nil
}

func alertWriteContext(ctx context.Context, taskID domain.ID) error {
	if err := requireActiveContext(ctx); err != nil {
		return fmt.Errorf("inspection task %s alert: %w", taskID, err)
	}
	return nil
}

func auditWriteContext(ctx context.Context, taskID domain.ID) error {
	if err := requireActiveContext(ctx); err != nil {
		return fmt.Errorf("inspection task %s audit: %w", taskID, err)
	}
	return nil
}

func shouldStopOverdueRun(ctx context.Context, processed int) error {
	if err := requireActiveContext(ctx); err != nil {
		return fmt.Errorf("overdue run after %d tasks: %w", processed, err)
	}
	return nil
}
