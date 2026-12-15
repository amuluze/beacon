//go:build !enterprise

package service

import (
	"context"

	"beacon/pkg/secret"
	"beacon/service/agent"
	"common/database"

	"github.com/gofiber/fiber/v2"
)

// editionState is the build-time extension point. Community builds have no
// runtime extensions: routes are absent, admission stays local, and lifecycle
// hooks are no-ops.
type editionState struct{}

func newEditionState(_ *Config, _ *database.DB, _ *secret.Cipher) (editionState, error) {
	return editionState{}, nil
}

func (editionState) registerRoutes(_ *Router, _ fiber.Router) {}

func (editionState) start(_ context.Context) {}

func (editionState) stop() {}

func (editionState) configureAgent(_ *agent.Service) {}
