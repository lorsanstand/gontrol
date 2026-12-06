package service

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

//go:generate mockgen -destination=mocks/mock_task_repo.go -package=mocks . tasksRepository
type tasksRepository interface {
	CreateTask(ctx context.Context, task modelsHub.Task) (*modelsHub.Task, error)
	GetTaskByID(ctx context.Context, id uuid.UUID) (*modelsHub.Task, error)
	GetTasksByAgentID(ctx context.Context, agentID uuid.UUID) ([]modelsHub.Task, error)
	NextTaskByAgentID(ctx context.Context, agentID uuid.UUID) (*modelsHub.Task, error)
	EditStatusByID(ctx context.Context, id uuid.UUID, status modelsHub.TaskStatus) error
	EditExecMSByID(ctx context.Context, id uuid.UUID, status modelsHub.TaskStatus, execTimeMS int) error
}

//go:generate mockgen -destination=mocks/mock_specs_repo.go -package=mocks . commandSpecsRepository
type commandSpecsRepository interface {
	SetCommandSpecs(ctx context.Context, agentID uuid.UUID, specs models.CommandSpecs) error
	GetCommandSpecs(ctx context.Context, agentID uuid.UUID) (models.CommandSpecs, error)
}

//go:generate mockgen -destination=mocks/mock_conn_repo.go -package=mocks . taskConnRepository
type taskConnRepository interface {
	NewConn(id uuid.UUID) <-chan *modelsHub.TaskResult
	Send(id uuid.UUID, result modelsHub.TaskResult) error
	SendAll(result modelsHub.TaskResult)
	Close(id uuid.UUID) error
}

type taskService interface {
	Pop(ctx context.Context, agentID uuid.UUID) (*modelsHub.Task, error)
}

type agentService interface {
	Get(ctx context.Context, id uuid.UUID) (*modelsHub.Agent, error)
	SetOnlineAgent(id uuid.UUID)
}

type generatorID func() (uuid.UUID, error)
