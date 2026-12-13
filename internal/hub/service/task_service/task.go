package task_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/service"
	"github.com/lorsanstand/gontrol/internal/hub/store"
	"github.com/lorsanstand/gontrol/internal/models"
)

// TaskService структура для работы с задачами для агента.
type TaskService struct {
	log       *slog.Logger
	store     tasksRepository
	specs     commandSpecsRepository
	connStore taskConnRepository
	genID     generatorID
}

func New(
	logger *slog.Logger,
	storage tasksRepository,
	specs commandSpecsRepository,
	connStorage taskConnRepository,
) *TaskService {
	return &TaskService{store: storage, log: logger, genID: uuid.NewV7, specs: specs, connStore: connStorage}
}

// Add создает задачу и назначает ее указанному агенту.
// Если нужного агента не существует, возвращается ErrAgentNotFound.
// Если задачу невозможно сохранить, возвращается ошибка.
func (t *TaskService) Add(ctx context.Context, taskCreate modelsHub.CreateTask) (*modelsHub.Task, error) {
	id, err := t.genID()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	taskSpecs := models.Task{ID: id, Command: taskCreate.Command, Args: taskCreate.Args}

	specs, err := t.specs.GetCommandSpecs(ctx, taskCreate.AgentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, service.ErrAgentNotFound
		}

		return nil, fmt.Errorf("get command specification: %w", err)
	}

	if err = specs.ValidateTask(taskSpecs); err != nil {
		return nil, fmt.Errorf("%w: %w", service.ErrValidation, err)
	}

	task := modelsHub.Task{
		ID:      id,
		AgentID: taskCreate.AgentID,
		Status:  modelsHub.TaskStatusPending,
		Command: taskCreate.Command,
		Args:    taskCreate.Args,
		ExecMs:  nil,
	}

	taskDB, err := t.store.CreateTask(ctx, task)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, service.ErrAgentNotFound
		}

		return nil, fmt.Errorf("create task: %w", err)
	}

	return taskDB, nil
}

// Pop меняет статус на processing и возвращает следующую ожидающую выполнения задачу для указанного агента.
// Возвращает nil, если у агента нет ожидающих выполнения задач.
// Возращает ErrTaskNotFound если задач нет.
func (t *TaskService) Pop(ctx context.Context, agentID uuid.UUID) (*modelsHub.Task, error) {
	taskDB, err := t.store.NextTaskByAgentID(ctx, agentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, service.ErrTaskNotFound
		}
		return nil, fmt.Errorf("get next task: %w", err)
	}

	err = t.store.EditStatusByID(ctx, taskDB.ID, modelsHub.TaskStatusProcessing)
	if err != nil {
		return nil, fmt.Errorf("edit status task: %w", err)
	}

	return taskDB, nil
}

// SaveResult отправляет результат задачи, время выполнения пользователю и меняет статус на completed.
// Возращает ErrTaskNotFound если задача не существует.
func (t *TaskService) SaveResult(ctx context.Context, id uuid.UUID, result []byte, execMS int) error {
	err := t.store.EditExecMSByID(ctx, id, modelsHub.TaskStatusCompleted, execMS)
	if err != nil {
		if errors.Is(err, store.ErrChangeData) {
			return service.ErrTaskNotFound
		}
		return fmt.Errorf("save result task: %w", err)
	}

	// TODO: в будущем добавить UserID для отправления отдельно
	taskResult := modelsHub.TaskResult{Result: result, ID: id, ExecMs: execMS}
	t.connStore.SendAll(taskResult)

	return nil
}

// GetByID отдает задачу по id.
// Если задача не найдена возращается ErrTaskNotFound.
func (t *TaskService) GetByID(ctx context.Context, id uuid.UUID) (*modelsHub.Task, error) {
	taskDB, err := t.store.GetTaskByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, service.ErrTaskNotFound
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	return taskDB, nil
}

// GetByAgentID отдает задачи по id агента.
// Если задача не найдена возращается пустой слайс.
func (t *TaskService) GetByAgentID(ctx context.Context, id uuid.UUID) ([]modelsHub.Task, error) {
	taskDB, err := t.store.GetTasksByAgentID(ctx, id)
	if err != nil {
		return []modelsHub.Task{}, fmt.Errorf("get tasks: %w", err)
	}

	return taskDB, nil
}

// NewConnection создает новое соединение для получения результата задачи.
// Возращает канал, который будет передавать результаты.
func (t *TaskService) NewConnection(userID uuid.UUID) <-chan *modelsHub.TaskResult {
	return t.connStore.NewConn(userID)
}

// CloseConnection закрывает соединение.
// Если соединение с таким id не найдено, возращает ErrUserNotFound.
func (t *TaskService) CloseConnection(userID uuid.UUID) error {
	if err := t.connStore.Close(userID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return service.ErrUserNotFound
		}

		return fmt.Errorf("close connection: %w", err)
	}

	return nil
}
