package scheduler

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"
)

func callHandler(ctx context.Context, handler Handler) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("scheduler: task panic: %v\n%s", recovered, debug.Stack())
		}
	}()
	return handler(ctx)
}

func cloneTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	result := new(time.Time)
	*result = *value
	return result
}
