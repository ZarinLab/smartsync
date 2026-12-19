// Copyright (C) 2022 Check Point Software Technologies Ltd. All rights reserved.

// Licensed under the Apache License, Version 2.0 (the "License");
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package flock

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"openappsec.io/errors"
	"openappsec.io/log"
)

const (
	confKeyFlockBase = "flock."
	confKeyFlockRoot = confKeyFlockBase + "root"
	confKeyFlockTTL  = confKeyFlockBase + "ttl"
)

// Configuration exposes an interface of configuration related actions
type Configuration interface {
	GetString(key string) (string, error)
	GetDuration(key string) (time.Duration, error)
	GetInt(key string) (int, error)
	GetBool(key string) (bool, error)
}

// Adapter for simple flock
type Adapter struct {
	root    string
	ttl     time.Duration
	mu      sync.Mutex
	timers  map[string]*time.Timer
	stopped bool
}

// NewAdapter create a new flock adapter
func NewAdapter(conf Configuration) (*Adapter, error) {
	root, err := conf.GetString(confKeyFlockRoot)
	if err != nil {
		return nil, errors.Wrap(err, "failed to load root directory")
	}
	ttl, err := conf.GetDuration(confKeyFlockTTL)
	if err != nil {
		return nil, errors.Wrap(err, "failed to load ttl")
	}

	if ttl <= 0 {
		return nil, errors.New("flock.ttl must be positive")
	}
	// Require the configured volume to be mounted and writable. Never create
	// a missing data root on the container filesystem.
	probe, err := os.CreateTemp(root, ".smartsync-startup-*")
	if err != nil {
		return nil, err
	}
	closeErr := probe.Close()
	if err := os.Remove(probe.Name()); err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	// Standalone mode has one owner. Discard only our stale lock markers.
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), markerPrefix) {
			if err := os.Remove(filepath.Join(root, entry.Name())); err != nil {
				return nil, err
			}
		}
	}
	return &Adapter{root: root, ttl: ttl, timers: make(map[string]*time.Timer)}, nil
}

const markerPrefix = ".smartsync-lock-"

func (a *Adapter) marker(key string) string {
	return filepath.Join(a.root, fmt.Sprintf("%s%x", markerPrefix, sha256.Sum256([]byte(key))))
}

// Lock reserves a learning window until expiry or explicit release.
func (a *Adapter) Lock(ctx context.Context, key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped || a.timers[key] != nil {
		return false
	}
	marker := a.marker(key)
	file, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		log.WithContext(ctx).Errorf("failed to acquire lock: %v", err)
		return false
	}
	if err := file.Close(); err != nil {
		os.Remove(marker)
		return false
	}

	var timer *time.Timer
	timer = time.AfterFunc(a.ttl, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		// A retry can acquire the same key before this callback executes.
		if a.timers[key] != timer {
			return
		}
		if err := a.release(key); err != nil {
			log.Warnf("failed to expire lock: %v", err)
		}
	})
	a.timers[key] = timer
	return true
}

// release must be called with mu held.
func (a *Adapter) release(key string) error {
	if timer := a.timers[key]; timer != nil {
		timer.Stop()
		delete(a.timers, key)
		if err := os.Remove(a.marker(key)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (a *Adapter) Unlock(_ context.Context, key string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.release(key)
}

// TearDown releases this process's markers without removing unrelated files.
func (a *Adapter) TearDown(_ context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopped = true
	var first error
	for key := range a.timers {
		if err := a.release(key); err != nil && first == nil {
			first = err
		}
	}
	return first
}
