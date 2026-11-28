package handler

import (
	"context"

	"github.com/google/uuid"
	"github.com/lorsanstand/gontrol/internal/models"
)

//go:generate mockgen -destination=mocks/mock_task_service.go -package=mocks . taskService
type taskService interface {
	SaveResult(ctx context.Context, id uuid.UUID, result string, timeExecMS int) error
}

//go:generate mockgen -destination=mocks/mock_heartbeat_service.go -package=mocks . heartbeatService
type heartbeatService interface {
	Handle(ctx context.Context, req models.HeartbeatRequest) (*models.HeartbeatResponse, error)
}

//go:generate mockgen -destination=mocks/mock_agent_service.go -package=mocks . agentService
type agentService interface {
	Register(ctx context.Context, req models.RegisterAgentRequest) (*models.RegisterAgentResponse, error)
}

//go:generate mockgen -destination=mocks/mock_validator.go -package=mocks . validatorInterface
type validatorInterface interface {
	StructCtx(ctx context.Context, s any) error
}
