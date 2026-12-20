package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
)

type failingVisitStore struct {
	session.Store
	err error
}

func (s failingVisitStore) TouchToken(context.Context, session.TokenHash, time.Time) error {
	return s.err
}

func TestResolveFailsIfLastVisitCannotBeSaved(t *testing.T) {
	ctx := t.Context()
	svc, store, clock := newService(t)
	_, token, err := svc.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	start := clock.now()
	clock.t = start.Add(time.Hour + time.Nanosecond)
	writeErr := errors.New("visit update unavailable")
	lookup := session.New(failingVisitStore{Store: store, err: writeErr}, session.WithClock(clock.now))
	got, err := lookup.Resolve(ctx, token)
	if !errors.Is(err, writeErr) || got != (session.Session{}) {
		t.Fatal("failed visit update must return the storage error and no session")
	}
	stored, err := store.SessionByToken(ctx, session.HashToken(token))
	if err != nil || !stored.TokenLastSeen.Equal(start) {
		t.Fatal("failed visit update must leave the previous timestamp intact")
	}
	if _, err := svc.Resolve(ctx, token); err != nil {
		t.Fatalf("retry after recovery: %v", err)
	}
}

type cleanupStore struct {
	session.Store
	expiredErr, unusedErr error
	unusedCalled          bool
}

func (s *cleanupStore) DeleteExpired(context.Context, time.Time) (int, error) {
	return 2, s.expiredErr
}

func (s *cleanupStore) DeleteUnused(context.Context, time.Time) (int, error) {
	s.unusedCalled = true
	return 1, s.unusedErr
}

func TestCleanupReportsPartialCountsOnStorageFailure(t *testing.T) {
	expiredErr := errors.New("expired sessions unavailable")
	unusedErr := errors.New("unused sessions unavailable")
	for _, tc := range []struct {
		name       string
		store      cleanupStore
		wantErr    error
		wantCount  int
		wantUnused bool
	}{
		{"first stage stops cleanup", cleanupStore{expiredErr: expiredErr}, expiredErr, 2, false},
		{"second stage retains both counts", cleanupStore{unusedErr: unusedErr}, unusedErr, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			count, err := session.New(&tc.store).Cleanup(t.Context())
			if !errors.Is(err, tc.wantErr) || count != tc.wantCount || tc.store.unusedCalled != tc.wantUnused {
				t.Fatalf("Cleanup: count=%d err=%v unusedCalled=%v", count, err, tc.store.unusedCalled)
			}
		})
	}
}
