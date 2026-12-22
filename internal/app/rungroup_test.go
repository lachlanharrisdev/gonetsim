package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func blocked() func(context.Context) error {
	return func(ctx context.Context) error { return ctx.Err() }
}

func TestRunAllSuccess(t *testing.T) {
	var mu sync.Mutex
	var ran []int
	run := func(i int) func(context.Context) error {
		return func(context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			ran = append(ran, i)
			return nil
		}
	}
	err := RunAll(t.Context(), run(1), run(2))
	require.NoError(t, err)
	assert.Len(t, ran, 2)
}

func TestRunAllEmpty(t *testing.T) {
	assert.NoError(t, RunAll(t.Context()))
}

func TestRunAllFirstError(t *testing.T) {
	want := errors.New("listener failed")
	err := RunAll(t.Context(),
		blocked(),
		func(context.Context) error { return want },
	)
	assert.ErrorIs(t, err, want)
}

func TestRunAllErrorCancelsTheRest(t *testing.T) {
	longRan := make(chan error, 1)
	err := RunAll(t.Context(),
		func(ctx context.Context) error {
			<-ctx.Done()
			longRan <- ctx.Err()
			return ctx.Err()
		},
		func(context.Context) error { return errors.New("fail fast") },
	)
	assert.Error(t, err)
	assert.ErrorIs(t, <-longRan, context.Canceled)
}

func TestRunAllParentCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()
	// a cancelled parent is a clean shutdown, not an error.
	assert.NoError(t, RunAll(ctx, blocked()))
}
