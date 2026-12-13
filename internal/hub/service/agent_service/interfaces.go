package agent_service

import (
	"context"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/models"
)

//go:generate mockgen -destination=mocks/mock_agent_repo.go -package=mocks . agentRepository
type agentRepository interface {
	CreateAgent(ctx context.Context, agent modelsHub.Agent) (*modelsHub.Agent, error)
	GetAgentByID(ctx context.Context, id uuid.UUID) (*modelsHub.Agent, error)
	GetAllAgents(ctx context.Context) ([]modelsHub.Agent, error)
	EditDescByID(ctx context.Context, id uuid.UUID, desc string) error
	EditNameByID(ctx context.Context, id uuid.UUID, name string) error
}

//go:generate mockgen -destination=mocks/mock_agent_state.go -package=mocks . agentStateRepository
type agentStateRepository interface {
	GetStatus(id uuid.UUID) bool
	SetOnline(id uuid.UUID)
}

//go:generate mockgen -destination=mocks/mock_specs_repo.go -package=mocks . commandSpecsRepository
type commandSpecsRepository interface {
	SetCommandSpecs(ctx context.Context, agentID uuid.UUID, specs models.CommandSpecs) error
	GetCommandSpecs(ctx context.Context, agentID uuid.UUID) (models.CommandSpecs, error)
}
type generatorID func() (uuid.UUID, error)
