package regression

import (
	"context"
	"errors"
	"time"
)

func QueryContext(ctx context.Context) context.Context {
	return ctx
}

func ContextError(ctx context.Context) error {
	return ctx.Err()
}

func IsCanceled(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.Canceled)
}

func IsDeadlineExceeded(ctx context.Context) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded)
}

func WithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, timeout)
}

func WithCancel(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(ctx)
}

func Background() context.Context {
	return context.Background()
}

func TODO() context.Context {
	return context.TODO()
}

func ShouldAbort(ctx context.Context) bool {
	return ctx.Err() != nil
}

func NormalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
