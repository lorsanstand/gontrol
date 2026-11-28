package handler

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	protov1 "github.com/lorsanstand/gontrol/contracts/gen/proto/v1"
	"github.com/lorsanstand/gontrol/internal/models"
	"github.com/stretchr/testify/require"
)

func Test_toRegisterAgentRequestDTO(t *testing.T) {
	minVal := int64(1)
	maxVal := int64(100)
	minLenVal := int64(3)
	maxLenVal := int64(32)

	tests := []struct {
		name      string
		req       *protov1.RegisterAgentRequest
		expected  *models.RegisterAgentRequest
		expectErr bool
	}{
		{
			name:      "nil request",
			req:       nil,
			expected:  nil,
			expectErr: true,
		},
		{
			name: "empty request",
			req: &protov1.RegisterAgentRequest{
				Os:           "linux",
				Hostname:     "node-01",
				CommandSpecs: nil,
			},
			expected: &models.RegisterAgentRequest{
				OS:           "linux",
				Hostname:     "node-01",
				CommandSpecs: models.CommandSpecs{},
			},
			expectErr: false,
		},
		{
			name: "full request with specs and nil elements skipped",
			req: &protov1.RegisterAgentRequest{
				Os:       "darwin",
				Hostname: "macbook-pro",
				CommandSpecs: []*protov1.CommandSpec{
					nil,
					{
						Command: "restart",
						Label:   "Restart Service",
						Args: []*protov1.ArgSpec{
							nil,
							{
								Label:     "Timeout",
								Type:      "int",
								Name:      "timeout",
								Required:  true,
								Min:       &minVal,
								Max:       &maxVal,
								MinLength: &minLenVal,
								MaxLength: &maxLenVal,
							},
							{
								Label:    "Force",
								Type:     "bool",
								Name:     "force",
								Required: false,
							},
						},
					},
				},
			},
			expected: &models.RegisterAgentRequest{
				OS:       "darwin",
				Hostname: "macbook-pro",
				CommandSpecs: models.CommandSpecs{
					"restart": {
						Command: "restart",
						Label:   "Restart Service",
						Args: []models.ArgSpec{
							{
								Label:     "Timeout",
								Type:      models.ArgType("int"),
								Name:      "timeout",
								Required:  true,
								Min:       ptrInt64ToInt(&minVal),
								Max:       ptrInt64ToInt(&maxVal),
								MinLength: ptrInt64ToInt(&minLenVal),
								MaxLength: ptrInt64ToInt(&maxLenVal),
							},
							{
								Label:    "Force",
								Type:     models.ArgType("bool"),
								Name:     "force",
								Required: false,
							},
						},
					},
				},
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := toRegisterAgentRequestDTO(tt.req)
			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.expected, actual)
		})
	}
}

func Test_ptrInt64ToInt(t *testing.T) {
	val := int64(42)
	expectedVal := int(val)

	tests := []struct {
		name     string
		input    *int64
		expected *int
	}{
		{
			name:     "nil pointer",
			input:    nil,
			expected: nil,
		},
		{
			name:     "valid int64 pointer",
			input:    &val,
			expected: &expectedVal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := ptrInt64ToInt(tt.input)
			require.Equal(t, tt.expected, actual)
		})
	}
}

func Test_toArgSpec(t *testing.T) {
	minVal := int64(0)
	maxVal := int64(10)
	minLenVal := int64(1)
	maxLenVal := int64(255)

	tests := []struct {
		name     string
		argProto *protov1.ArgSpec
		expected models.ArgSpec
	}{
		{
			name:     "nil argProto",
			argProto: nil,
			expected: models.ArgSpec{},
		},
		{
			name: "with bounds",
			argProto: &protov1.ArgSpec{
				Label:     "Host",
				Type:      "string",
				Name:      "host",
				Required:  true,
				Min:       &minVal,
				Max:       &maxVal,
				MinLength: &minLenVal,
				MaxLength: &maxLenVal,
			},
			expected: models.ArgSpec{
				Label:     "Host",
				Type:      models.ArgType("string"),
				Name:      "host",
				Required:  true,
				Min:       ptrInt64ToInt(&minVal),
				Max:       ptrInt64ToInt(&maxVal),
				MinLength: ptrInt64ToInt(&minLenVal),
				MaxLength: ptrInt64ToInt(&maxLenVal),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := toArgSpec(tt.argProto)
			require.Equal(t, tt.expected, actual)
		})
	}
}

func Test_toProtoHearbeatResponse(t *testing.T) {
	agentID := uuid.New()
	taskID := uuid.New()

	tests := []struct {
		name     string
		hb       models.HeartbeatResponse
		expected *protov1.HeartbeatResponse
	}{
		{
			name: "without task",
			hb: models.HeartbeatResponse{
				AgentID: agentID,
				Task:    nil,
			},
			expected: &protov1.HeartbeatResponse{
				Id:   agentID.String(),
				Task: nil,
			},
		},
		{
			name: "with task and args",
			hb: models.HeartbeatResponse{
				AgentID: agentID,
				Task: &models.Task{
					ID:      taskID,
					Command: "ping",
					Args: map[string]json.RawMessage{
						"target": json.RawMessage(`"127.0.0.1"`),
						"count":  json.RawMessage(`3`),
					},
				},
			},
			expected: &protov1.HeartbeatResponse{
				Id: agentID.String(),
				Task: &protov1.Task{
					Id:      taskID.String(),
					Command: "ping",
					Args: map[string][]byte{
						"target": []byte(`"127.0.0.1"`),
						"count":  []byte(`3`),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := toProtoHearbeatResponse(tt.hb)
			require.Equal(t, tt.expected, actual)
		})
	}
}
