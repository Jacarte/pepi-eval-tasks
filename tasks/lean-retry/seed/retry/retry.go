// Package retry runs an operation again after failures, waiting between attempts.
package retry

import (
	"context"
	"errors"
	"time"
)

// Do calls fn until it returns nil, following the rules in SPEC.md.
func Do(ctx context.Context, attempts int, base time.Duration, fn func() error) error {
	return errors.New("not implemented")
}
