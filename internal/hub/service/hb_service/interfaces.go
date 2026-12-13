package hb_service

import (
	"context"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
)

type taskService interface {
	Pop(ctx context.Context, agentID uuid.UUID) (*modelsHub.Task, error)
}

type agentService interface {
	Get(ctx context.Context, id uuid.UUID) (*modelsHub.Agent, error)
	SetOnlineAgent(id uuid.UUID)
}
