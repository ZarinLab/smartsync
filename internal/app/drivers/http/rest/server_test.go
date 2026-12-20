package rest

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testListener struct {
	result chan error
}

func (s testListener) ListenAndServe() error          { return <-s.result }
func (s testListener) Shutdown(context.Context) error { close(s.result); return nil }

func TestStartReportsEitherListenerFailure(t *testing.T) {
	for _, name := range []string{"primary", "alternate"} {
		t.Run(name, func(t *testing.T) {
			primary := testListener{make(chan error, 1)}
			alternate := testListener{make(chan error, 1)}
			a := Adapter{server: primary, altServer: alternate}
			defer a.Stop(context.Background())
			failure := errors.New("bind failed")
			if name == "primary" {
				primary.result <- failure
			} else {
				alternate.result <- failure
			}
			result := make(chan error, 1)
			go func() { result <- a.Start() }()
			select {
			case err := <-result:
				if !errors.Is(err, failure) {
					t.Fatalf("got %v, want bind error", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("listener failure was hidden by the other server")
			}
		})
	}
}

type drainingListener struct {
	started chan struct{}
	release chan struct{}
	err     error
}

func (l *drainingListener) ListenAndServe() error { return nil }

func (l *drainingListener) Shutdown(ctx context.Context) error {
	close(l.started)
	select {
	case <-l.release:
		return l.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestStopDrainsBothListenersWithinOneDeadline(t *testing.T) {
	for _, tc := range []struct {
		name               string
		primary, alternate error
	}{
		{"success", nil, nil},
		{"alternate only", nil, errors.New("alternate failed")},
		{"primary only", errors.New("primary failed"), nil},
		{"both", errors.New("primary failed"), errors.New("alternate failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			p := &drainingListener{make(chan struct{}), make(chan struct{}), tc.primary}
			q := &drainingListener{make(chan struct{}), make(chan struct{}), tc.alternate}
			a := Adapter{server: p, altServer: q}
			done := make(chan error, 1)
			go func() { done <- a.Stop(ctx) }()
			for _, l := range []*drainingListener{p, q} {
				select {
				case <-l.started:
				case <-ctx.Done():
					t.Fatal("one listener blocked shutdown of the other")
				}
			}
			close(q.release)
			close(p.release)
			select {
			case err := <-done:
				if (err == nil) != (tc.primary == nil && tc.alternate == nil) {
					t.Fatalf("unexpected shutdown result: %v", err)
				}
				for _, cause := range []error{tc.primary, tc.alternate} {
					if cause != nil && !errors.Is(err, cause) {
						t.Fatalf("lost %v in %v", cause, err)
					}
				}
			case <-ctx.Done():
				t.Fatal("shutdown did not finish")
			}
		})
	}
}
