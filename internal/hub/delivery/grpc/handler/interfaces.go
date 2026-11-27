package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/lorsanstand/gontrol/internal/models"
)

type TaskService interface {
	SaveResult(ctx context.Context, id uuid.UUID, result string, timeExecMS int) error
}

type HeartbeatService interface {
	Handle(ctx context.Context, req models.HeartbeatRequest) (*models.HeartbeatResponse, error)
}

type AgentService interface {
	Register(ctx context.Context, req models.RegisterAgentRequest) (*models.RegisterAgentResponse, error)
}
