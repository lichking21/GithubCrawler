package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunWorkersPropagatesExecutionError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	want := errors.New("worker execution failed")
	stopped := make(chan struct{})

	err := runWorkers(ctx, 2, func(ctx context.Context, id int, ready chan<- struct{}, start <-chan struct{}) error {
		if id == 2 {
			defer close(stopped)
		}
		ready <- struct{}{}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-start:
		}

		if id == 1 {
			return want
		}
		<-ctx.Done()
		return ctx.Err()
	})

	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("remaining worker not stopped before returning")
	}
}

func TestRunWorkersPropagatesStartupError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	want := errors.New("channel setup failed")

	err := runWorkers(ctx, 2, func(ctx context.Context, id int, ready chan<- struct{}, start <-chan struct{}) error {
		if id == 1 {
			return want
		}
		ready <- struct{}{}
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected %v, got %v", want, err)
	}
}

func TestRunWorkersCompletesSuccessfully(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := runWorkers(ctx, 2, func(ctx context.Context, id int, ready chan<- struct{}, start <-chan struct{}) error {
		ready <- struct{}{}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-start:
			return nil
		}
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
