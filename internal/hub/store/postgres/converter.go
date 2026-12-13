package postgres

import (
	"encoding/json"
	"fmt"

	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	gen "github.com/lorsanstand/gontrol/internal/hub/store/postgres/gen"
	"github.com/lorsanstand/gontrol/internal/models"
)

func toTask(taskDB gen.Task) (*modelsHub.Task, error) {
	argsDB := new(map[string]json.RawMessage)
	status, err := modelsHub.TaskStatusParse(taskDB.Status)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(taskDB.Args, argsDB)
	if err != nil {
		return nil, fmt.Errorf("unmarshal args: %w", err)
	}

	return &modelsHub.Task{
		ID:        taskDB.ID,
		AgentID:   taskDB.AgentID,
		Status:    status,
		Command:   taskDB.Command,
		Args:      *argsDB,
		ExecMs:    taskDB.ExecMs,
		CreatedAt: taskDB.CreatedAt,
	}, nil
}

func toAgent(agentDB gen.Agent) (*modelsHub.Agent, error) {
	return &modelsHub.Agent{
		ID:          agentDB.ID,
		Name:        agentDB.Name,
		OS:          agentDB.Os,
		Hostname:    agentDB.Hostname,
		Description: agentDB.Description,
		CreatedAt:   agentDB.CreatedAt,
	}, nil
}

func toCommands(data json.RawMessage) (models.CommandSpecs, error) {
	var commands models.CommandSpecs

	err := json.Unmarshal(data, &commands)
	if err != nil {
		return models.CommandSpecs{}, err
	}

	return commands, nil
}

func toUser(userDB gen.GetUserByIDRow) (*modelsHub.User, error) {
	return &modelsHub.User{
		ID:        userDB.ID,
		Username:  userDB.Username,
		IsAdmin:   userDB.IsAdmin,
		CreatedAt: userDB.CreatedAt,
	}, nil
}

func toUserWithPasswordHash(userDB gen.User) (*modelsHub.UserWithPasswordHash, error) {
	return &modelsHub.UserWithPasswordHash{
		ID:           userDB.ID,
		Username:     userDB.Username,
		IsAdmin:      userDB.IsAdmin,
		PasswordHash: userDB.PasswordHash,
		CreatedAt:    userDB.CreatedAt,
	}, nil
}
