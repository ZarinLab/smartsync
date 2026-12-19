package flock

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type settings string

func (s settings) GetString(string) (string, error)        { return string(s), nil }
func (settings) GetDuration(string) (time.Duration, error) { return time.Minute, nil }
func (settings) GetBool(string) (bool, error)              { return false, nil }
func (settings) GetInt(string) (int, error)                { return 0, nil }

func TestSingleOwnerAndRetry(t *testing.T) {
	dir := t.TempDir()
	keep := filepath.Join(dir, "keep")
	if err := os.WriteFile(keep, nil, 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		a, err := NewAdapter(settings(dir))
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		const key = "asset/window"
		var wins atomic.Int32
		var wg sync.WaitGroup
		for range 16 {
			wg.Go(func() {
				if a.Lock(ctx, key) {
					wins.Add(1)
				}
			})
		}
		wg.Wait()
		if wins.Load() != 1 {
			t.Fatalf("lock acquired %d times", wins.Load())
		}
		time.Sleep(40 * time.Second)
		if err := a.Unlock(ctx, key); err != nil {
			t.Fatal(err)
		}
		if !a.Lock(ctx, key) {
			t.Fatal("retry denied")
		}
		time.Sleep(30 * time.Second)
		synctest.Wait()
		if a.Lock(ctx, key) {
			t.Fatal("old expiry removed the retry lock")
		}
		time.Sleep(time.Minute)
		synctest.Wait()
		if !a.Lock(ctx, key) {
			t.Fatal("lock did not expire")
		}
		if err := a.TearDown(ctx); err != nil {
			t.Fatal(err)
		}
		if a.Lock(ctx, key) {
			t.Fatal("lock acquired after shutdown")
		}
	})
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("unrelated file removed")
	}
}

func TestMissingVolume(t *testing.T) {
	root := t.TempDir() + "/missing"
	if _, err := NewAdapter(settings(root)); err == nil {
		t.Fatal("missing volume accepted")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("created a missing volume")
	}
}
