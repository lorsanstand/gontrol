package hub_client

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	protov1 "github.com/lorsanstand/gontrol/contracts/gen/proto/v1"
	"github.com/lorsanstand/gontrol/internal/models"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type hubAgentServiceClientStub struct {
	registerAgent  func(context.Context, *protov1.RegisterAgentRequest, ...grpc.CallOption) (*protov1.RegisterAgentResponse, error)
	sendHeartbeat  func(context.Context, *protov1.HeartbeatRequest, ...grpc.CallOption) (*protov1.HeartbeatResponse, error)
	sendTaskResult func(context.Context, *protov1.TaskResultRequest, ...grpc.CallOption) (*protov1.TaskResultResponse, error)
}

func (s hubAgentServiceClientStub) RegisterAgent(ctx context.Context, req *protov1.RegisterAgentRequest, opts ...grpc.CallOption) (*protov1.RegisterAgentResponse, error) {
	return s.registerAgent(ctx, req, opts...)
}

func (s hubAgentServiceClientStub) SendHeartbeat(ctx context.Context, req *protov1.HeartbeatRequest, opts ...grpc.CallOption) (*protov1.HeartbeatResponse, error) {
	return s.sendHeartbeat(ctx, req, opts...)
}

func (s hubAgentServiceClientStub) SendTaskResult(ctx context.Context, req *protov1.TaskResultRequest, opts ...grpc.CallOption) (*protov1.TaskResultResponse, error) {
	return s.sendTaskResult(ctx, req, opts...)
}

func TestHubClient_SendHeartbeat(t *testing.T) {
	agentID := uuid.New()
	taskID := uuid.New()
	errTest := errors.New("test error")
	ctx := context.Background()

	tests := []struct {
		name        string
		response    *protov1.HeartbeatResponse
		rpcErr      error
		expected    *models.HeartbeatResponse
		expectedErr error
	}{
		{
			name: "successful without task",
			response: &protov1.HeartbeatResponse{
				Id: agentID.String(),
			},
			expected: &models.HeartbeatResponse{AgentID: agentID},
		},
		{
			name: "successful with task",
			response: &protov1.HeartbeatResponse{
				Id: agentID.String(),
				Task: &protov1.Task{
					Id:      taskID.String(),
					Command: "ping",
					Args: map[string][]byte{
						"target": []byte(`"127.0.0.1"`),
					},
				},
			},
			expected: &models.HeartbeatResponse{
				AgentID: agentID,
				Task: &models.Task{
					ID:      taskID,
					Command: "ping",
					Args:    map[string]json.RawMessage{"target": json.RawMessage(`"127.0.0.1"`)},
				},
			},
		},
		{
			name:        "rpc error",
			rpcErr:      errTest,
			expectedErr: errTest,
		},
		{
			name: "invalid agent id",
			response: &protov1.HeartbeatResponse{
				Id: "invalid",
			},
			expectedErr: errors.New("parse agent id"),
		},
		{
			name: "invalid task id",
			response: &protov1.HeartbeatResponse{
				Id:   agentID.String(),
				Task: &protov1.Task{Id: "invalid"},
			},
			expectedErr: errors.New("parse id"),
		},
		{
			name:        "nil response",
			expectedErr: errors.New("nil pointer deference"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := hubAgentServiceClientStub{
				sendHeartbeat: func(_ context.Context, req *protov1.HeartbeatRequest, _ ...grpc.CallOption) (*protov1.HeartbeatResponse, error) {
					require.Equal(t, &protov1.HeartbeatRequest{Id: agentID.String()}, req)
					return tt.response, tt.rpcErr
				},
			}
			h := HubClient{client: client}

			actual, err := h.SendHeartbeat(ctx, models.HeartbeatRequest{AgentID: agentID})

			if tt.expectedErr != nil {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.expected, actual)
		})
	}
}

func TestHubClient_SendTaskResult(t *testing.T) {
	taskID := uuid.New()
	taskResult := models.TaskResult{ID: taskID, TimeExecMS: 42, Result: "completed"}
	errTest := errors.New("test error")

	tests := []struct {
		name        string
		rpcErr      error
		expectedErr error
	}{
		{name: "successful"},
		{name: "rpc error", rpcErr: errTest, expectedErr: errTest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := hubAgentServiceClientStub{
				sendTaskResult: func(_ context.Context, req *protov1.TaskResultRequest, _ ...grpc.CallOption) (*protov1.TaskResultResponse, error) {
					require.Equal(t, &protov1.TaskResultRequest{
						Id:         taskID.String(),
						TimeExecMs: 42,
						Result:     []byte("completed"),
					}, req)
					return &protov1.TaskResultResponse{}, tt.rpcErr
				},
			}
			h := HubClient{client: client}

			err := h.SendTaskResult(context.Background(), taskResult)

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.ErrorContains(t, err, "send task result to hub")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestHubClient_RegisterAgent(t *testing.T) {
	agentID := uuid.New()
	min, max := 1, 10
	createAgent := models.RegisterAgentRequest{
		OS:       "linux",
		Hostname: "test-host",
		CommandSpecs: models.CommandSpecs{
			"ping": {
				Command: "ping",
				Label:   "Ping host",
				Args: []models.ArgSpec{{
					Name:        "count",
					Label:       "Count",
					Type:        models.ArgInt,
					Required:    true,
					Placeholder: "number of packets",
					Min:         &min,
					Max:         &max,
					Enum:        []string{"1", "10"},
				}},
			},
		},
	}
	errTest := errors.New("test error")

	tests := []struct {
		name        string
		response    *protov1.RegisterAgentResponse
		rpcErr      error
		expected    *models.RegisterAgentResponse
		expectedErr error
	}{
		{
			name:     "successful",
			response: &protov1.RegisterAgentResponse{Id: agentID.String(), HeartbeatTtl: int64(30 * time.Second)},
			expected: &models.RegisterAgentResponse{ID: agentID, HeartbeatTTL: 30 * time.Second},
		},
		{
			name:        "rpc error",
			rpcErr:      errTest,
			expectedErr: errTest,
		},
		{
			name:        "invalid response id",
			response:    &protov1.RegisterAgentResponse{Id: "invalid"},
			expectedErr: errors.New("parse id"),
		},
		{
			name:        "nil response",
			expectedErr: errors.New("nil pointer deference"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := hubAgentServiceClientStub{
				registerAgent: func(_ context.Context, req *protov1.RegisterAgentRequest, _ ...grpc.CallOption) (*protov1.RegisterAgentResponse, error) {
					require.Equal(t, &protov1.RegisterAgentRequest{
						Os:       "linux",
						Hostname: "test-host",
						CommandSpecs: []*protov1.CommandSpec{{
							Command: "ping",
							Label:   "Ping host",
							Args: []*protov1.ArgSpec{{
								Name:        "count",
								Label:       "Count",
								Type:        "integer",
								Required:    true,
								Placeholder: "number of packets",
								Min:         int64Pointer(1),
								Max:         int64Pointer(10),
								Enum:        []string{"1", "10"},
							}},
						}},
					}, req)
					return tt.response, tt.rpcErr
				},
			}
			h := HubClient{client: client}

			actual, err := h.RegisterAgent(context.Background(), createAgent)

			if tt.expectedErr != nil {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.expected, actual)
		})
	}
}

func int64Pointer(value int64) *int64 {
	return &value
}
