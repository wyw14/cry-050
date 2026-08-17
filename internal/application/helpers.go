package application

import (
	"errors"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

func isNotFound(err error) bool {
	return errors.Is(err, domain.ErrNotFound)
}

func zeroTime() time.Time { return time.Time{} }
