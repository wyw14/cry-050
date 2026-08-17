package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Common domain error types used across aggregates.

var (
	ErrNotFound          = errors.New("domain: not found")
	ErrConflict          = errors.New("domain: conflict")
	ErrInvalidArgument   = errors.New("domain: invalid argument")
	ErrPermissionDenied  = errors.New("domain: permission denied")
	ErrStateTransition   = errors.New("domain: invalid state transition")
	ErrInvariantViolated = errors.New("domain: invariant violated")
	ErrDuplicate         = errors.New("domain: duplicate")
	ErrTimeout           = errors.New("domain: timeout")
)

type ID string

func NewID() ID {
	return ID(uuid.NewString())
}

func (i ID) String() string { return string(i) }

func (i ID) IsZero() bool { return i == "" }

// Page is the common pagination contract used by all list endpoints.
type Page struct {
	Limit  int
	Offset int
}

func (p Page) Normalize() Page {
	if p.Limit <= 0 || p.Limit > 200 {
		p.Limit = 20
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	return p
}

// Sort represents an allowed sort field with direction.
type Sort struct {
	Field     string
	Direction string
}

// Filter is a whitelist of allowed filters, each key/value is opaque to caller.
type Filter map[string]string

// Clock abstracts time so tests can be deterministic.
type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

// ContextKey is the typed key for context values.
type ContextKey string

const (
	ContextKeyRequestID ContextKey = "request_id"
	ContextKeyActor     ContextKey = "actor"
)

// Actor represents the user performing an action.
type Actor struct {
	ID        string
	Name      string
	Role      string
	KitchenID string
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	v, ok := ctx.Value(ContextKeyActor).(Actor)
	return v, ok
}

func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyRequestID).(string)
	return v
}

func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, ContextKeyActor, a)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ContextKeyRequestID, id)
}
