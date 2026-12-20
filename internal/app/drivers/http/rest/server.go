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

package rest

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"openappsec.io/errors"
	"openappsec.io/errors/errorloader"
	"openappsec.io/health"
	"openappsec.io/log"
	"openappsec.io/smartsync-service/models"
)

const (
	serverConfBaseKey    = "server"
	serverPortConfKey    = serverConfBaseKey + ".port"
	serverAltPortConfKey = serverConfBaseKey + ".alternative_port"
	serverTimeoutConfKey = serverConfBaseKey + ".timeout"

	errorsConfBaseKey = "errors"
	errorsFilePathKey = errorsConfBaseKey + ".filepath"
	errorsCodeKey     = errorsConfBaseKey + ".code"
)

// Configuration exposes an interface of configuration related actions
type Configuration interface {
	SetMany(ctx context.Context, conf map[string]interface{}) error
	Set(ctx context.Context, key string, value interface{}) error
	Get(key string) interface{}
	GetString(key string) (string, error)
	GetInt(key string) (int, error)
	GetDuration(key string) (time.Duration, error)
	GetAll() map[string]interface{}
	IsSet(key string) bool
}

// HealthService exposes an interface of health related actions
type HealthService interface {
	Live() health.LivenessResponse
	Ready(ctx context.Context) health.ReadinessResponse
	AddReadinessChecker(checker health.Checker)
}

// AppService exposes the domain interface for handling events
type AppService interface {
	ProcessSyncRequest(ctx context.Context, ids models.SyncID) error
	ReadS3Files(ctx context.Context, ids models.SyncID) ([]byte, error)
}

// Server http server interface
type Server interface {
	ListenAndServe() error
	Shutdown(ctx context.Context) error
}

// Adapter server adapter
type Adapter struct {
	server    Server
	altServer Server
	appSrv    AppService
	conf      Configuration
	healthSvc HealthService
}

// Start REST webserver
func (a *Adapter) Start() error {
	log.WithContext(context.Background()).Infoln("Server is starting...")
	// Main shuts down both listeners on the first failure. Neither sender
	// may block if the other listener fails or shutdown has already started.
	errCh := make(chan error, 2)
	go func() { errCh <- a.server.ListenAndServe() }()
	go func() { errCh <- a.altServer.ListenAndServe() }()
	return <-errCh
}

// Stop closes both listeners to new requests before waiting for active
// requests to finish. Both drains share the caller's deadline.
func (a *Adapter) Stop(ctx context.Context) error {
	log.WithContext(ctx).Infoln("Shutting down server...")
	drain := func(name string, server Server) error {
		if err := server.Shutdown(ctx); err != nil {
			return fmt.Errorf("drain %s listener: %w", name, err)
		}
		return nil
	}
	primary := make(chan error, 1)
	go func() { primary <- drain("primary", a.server) }()
	alternate := drain("alternate", a.altServer)
	return stderrors.Join(<-primary, alternate)
}

// NewAdapter is a rest adapter provider
func NewAdapter(cs Configuration, hs HealthService, appsvc AppService) (*Adapter, error) {
	ra := Adapter{
		appSrv:    appsvc,
		conf:      cs,
		healthSvc: hs,
	}

	serverTimeout, err := cs.GetDuration(serverTimeoutConfKey)
	if err != nil {
		return nil, err
	}

	if serverTimeout <= 0 {
		return nil, errors.New("server.timeout must be positive")
	}
	r := ra.newRouter(serverTimeout)
	server := &http.Server{
		Handler:           r,
		ReadHeaderTimeout: serverTimeout,
	}

	altServer := &http.Server{
		Handler:           r,
		ReadHeaderTimeout: serverTimeout,
	}

	errorsPath, err := cs.GetString(errorsFilePathKey)
	if err != nil {
		return nil, err
	}

	errorsCode, err := cs.GetString(errorsCodeKey)
	if err != nil {
		return nil, err
	}

	// init the error loader singleton
	err = errorloader.Configure(errorsPath, errorsCode)
	if err != nil {
		return nil, err
	}

	port, err := cs.GetInt(serverPortConfKey)
	if err != nil {
		return nil, err
	}

	if port < 1 || port > 65535 {
		return nil, errors.New("server.port must be between 1 and 65535")
	}
	server.Addr = ":" + strconv.Itoa(port)

	ra.server = server

	altPort, err := cs.GetInt(serverAltPortConfKey)
	if err != nil {
		return nil, err
	}

	if altPort < 1 || altPort > 65535 || altPort == port {
		return nil, errors.New("server.alternative_port must be a distinct port between 1 and 65535")
	}
	altServer.Addr = ":" + strconv.Itoa(altPort)

	ra.altServer = altServer

	return &ra, nil
}
