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
