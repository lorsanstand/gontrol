package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/service/task_service"
	"github.com/lorsanstand/gontrol/internal/utils"
)

type TaskHandler struct {
	log       *slog.Logger
	task      *task_service.TaskService
	validator *validator.Validate
}

func NewTaskHandler(logger *slog.Logger, task *task_service.TaskService) *TaskHandler {
	return &TaskHandler{task: task, log: logger, validator: validator.New()}
}

func (t *TaskHandler) PostCreateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var taskRequest modelsHub.CreateTask

	err := json.NewDecoder(r.Body).Decode(&taskRequest)
	if err != nil {
		t.log.Debug("invalid json", slog.Any("error", err))
		utils.WriteError(w, "Invalid json", http.StatusBadRequest)
		return
	}

	if err = t.validator.StructCtx(ctx, taskRequest); err != nil {
		utils.WriteError(w, utils.FormatValidationErrors(err), http.StatusBadRequest)
		return
	}

	task, err := t.task.Add(ctx, taskRequest)
	if err != nil {
		ReturnErrors(w, "error create new task", err)
		return
	}

	utils.WriteJSON(w, task, http.StatusCreated)
}

func (t *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := r.PathValue("id")
	if agentID == "" {
		t.log.Debug("task ID is empty")
		utils.WriteError(w, "task ID is required", http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(agentID)
	if err != nil {
		t.log.Debug("invalid task ID", slog.String("taskID", agentID), slog.Any("error", err))
		utils.WriteError(w, "invalid task ID format: must be a valid UUID", http.StatusBadRequest)
		return
	}

	task, err := t.task.GetByID(ctx, id)
	if err != nil {
		ReturnErrors(w, "error get task", err)
		return
	}

	utils.WriteJSON(w, task, http.StatusOK)
}

func (t *TaskHandler) GetTaskByAgentID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	agentID := r.PathValue("id")
	if agentID == "" {
		t.log.Debug("agent ID is empty")
		utils.WriteError(w, "agent ID is required", http.StatusBadRequest)
		return
	}

	id, err := uuid.Parse(agentID)
	if err != nil {
		t.log.Debug("invalid agent ID", slog.String("AgentID", agentID), slog.Any("error", err))
		utils.WriteError(w, "invalid agent ID format: must be a valid UUID", http.StatusBadRequest)
		return
	}

	tasks, err := t.task.GetByAgentID(ctx, id)
	if err != nil {
		ReturnErrors(w, "error get task", err)
		return
	}

	utils.WriteJSON(w, tasks, http.StatusOK)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:    1024,
	WriteBufferSize:   1024,
	EnableCompression: true,
}

func (t *TaskHandler) WsConnectionTaskResult(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		t.log.Error("error upgrade to websocket", slog.Any("error", err))
		utils.WriteError(w, "failed upgrade to websocket, please try again", http.StatusInternalServerError)
		return
	}
	defer ws.Close()

	// TODO: Заглушка. Заменить после добавления пользователей
	userID := uuid.New()

	resultCh := t.task.NewConnection(userID)
	defer func() {
		if err := t.task.CloseConnection(userID); err != nil {
			t.log.Error("error close connection task", slog.Any("error", err))
		}
	}()

	closeCh := make(chan struct{})
	go func() {
		_, _, err := ws.ReadMessage()
		if err != nil {
			t.log.Info("websocket connection close", slog.Any("error", err))
		}
		close(closeCh)
	}()

	for {
		select {
		case result := <-resultCh:
			resp := struct {
				ID     uuid.UUID `json:"id"`
				Result string    `json:"result"`
				ExecMs int       `json:"exec_ms"`
			}{
				ID:     result.ID,
				Result: string(result.Result),
				ExecMs: result.ExecMs,
			}

			err := ws.WriteJSON(resp)
			if err != nil {
				t.log.Error("error write json in ws", slog.Any("error", err))
			}

		case <-closeCh:
			return
		}
	}
}
