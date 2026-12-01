package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	protov1 "github.com/lorsanstand/gontrol/contracts/gen/proto/v1"
	"github.com/lorsanstand/gontrol/internal/hub"
	"github.com/lorsanstand/gontrol/internal/hub/delivery/grpc/handler/mocks"
	"github.com/lorsanstand/gontrol/internal/hub/service"
	"github.com/lorsanstand/gontrol/internal/models"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newApiServer(a agentService, t taskService, h heartbeatService, v validatorInterface) *ServerAPI {
	return &ServerAPI{log: slog.Default(), agent: a, task: t, hb: h, validator: v}
}

func TestServerAPI_RegisterAgent(t *testing.T) {
	req := &protov1.RegisterAgentRequest{
		Os:       "test_os",
		Hostname: "test_hostname",
		CommandSpecs: []*protov1.CommandSpec{
			{Command: "test_command",
				Label: "test_label",
				Args: []*protov1.ArgSpec{
					{Name: "test_name", Label: "test_label", Type: "string", Required: true},
				},
			},
		},
	}

	reqDTO, err := toRegisterAgentRequestDTO(req)
	require.NoError(t, err)
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")

	respDTO := models.RegisterAgentResponse{ID: id, HeartbeatTTL: hub.TimeSendHeartbeat * time.Second}
	expected := &protov1.RegisterAgentResponse{Id: respDTO.ID.String(), HeartbeatTtl: int64(respDTO.HeartbeatTTL)}

	errTest := errors.New("err")

	tests := []struct {
		name       string
		expectErr  error
		expected   *protov1.RegisterAgentResponse
		setupMocks func(
			a *mocks.MockagentService,
			v *mocks.MockvalidatorInterface)
	}{
		{
			name:      "successful",
			expectErr: nil,
			expected:  expected,
			setupMocks: func(a *mocks.MockagentService, v *mocks.MockvalidatorInterface) {
				a.EXPECT().Register(gomock.Any(), *reqDTO).Return(&respDTO, nil).Times(1)
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(nil).Times(1)
			},
		},
		{
			name:      "error register agent service",
			expectErr: ErrUnhandled,
			expected:  nil,
			setupMocks: func(a *mocks.MockagentService, v *mocks.MockvalidatorInterface) {
				a.EXPECT().Register(gomock.Any(), *reqDTO).Return(nil, errTest).Times(1)
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(nil).Times(1)
			},
		},
		{
			name:      "error validate",
			expectErr: status.Error(codes.InvalidArgument, errTest.Error()),
			expected:  nil,
			setupMocks: func(a *mocks.MockagentService, v *mocks.MockvalidatorInterface) {
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		runner := func(t *testing.T) {
			ctl := gomock.NewController(t)
			a := mocks.NewMockagentService(ctl)
			tk := mocks.NewMocktaskService(ctl)
			h := mocks.NewMockheartbeatService(ctl)
			v := mocks.NewMockvalidatorInterface(ctl)

			tt.setupMocks(a, v)

			api := newApiServer(a, tk, h, v)
			ctx := context.Background()

			resp, err := api.RegisterAgent(ctx, req)
			require.Equal(t, tt.expected, resp)
			require.ErrorIs(t, err, tt.expectErr)
		}

		t.Run(tt.name, runner)
	}
}

func TestServerAPI_SendHeartbeat(t *testing.T) {
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	taskID := uuid.MustParse("113f3a3b-3a0b-7123-8456-426614174000")

	req := &protov1.HeartbeatRequest{Id: id.String()}
	reqDTO := models.HeartbeatRequest{AgentID: id}

	respDTO := models.HeartbeatResponse{AgentID: id,
		Task: &models.Task{ID: taskID,
			Command: "test_command",
			Args:    map[string]json.RawMessage{"test_args": {}},
		},
	}
	expected := toProtoHearbeatResponse(respDTO)

	errTest := errors.New("err")

	tests := []struct {
		name       string
		expectErr  error
		expected   *protov1.HeartbeatResponse
		setupMocks func(h *mocks.MockheartbeatService)
	}{
		{
			name:      "successful",
			expectErr: nil,
			expected:  expected,
			setupMocks: func(h *mocks.MockheartbeatService) {
				h.EXPECT().Handle(gomock.Any(), reqDTO).Return(&respDTO, nil).Times(1)
			},
		},
		{
			name:      "error agent not found",
			expectErr: ErrAgentNotFound,
			expected:  nil,
			setupMocks: func(h *mocks.MockheartbeatService) {
				h.EXPECT().Handle(gomock.Any(), reqDTO).Return(nil, service.ErrAgentNotFound).Times(1)
			},
		},
		{
			name:      "error unhandled save heartbeat",
			expectErr: ErrUnhandled,
			expected:  nil,
			setupMocks: func(h *mocks.MockheartbeatService) {
				h.EXPECT().Handle(gomock.Any(), reqDTO).Return(nil, errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		runner := func(t *testing.T) {
			ctl := gomock.NewController(t)
			a := mocks.NewMockagentService(ctl)
			tk := mocks.NewMocktaskService(ctl)
			h := mocks.NewMockheartbeatService(ctl)
			v := mocks.NewMockvalidatorInterface(ctl)

			tt.setupMocks(h)

			api := newApiServer(a, tk, h, v)
			ctx := context.Background()

			resp, err := api.SendHeartbeat(ctx, req)
			require.Equal(t, tt.expected, resp)
			require.ErrorIs(t, err, tt.expectErr)
		}

		t.Run(tt.name, runner)
	}
}

func TestServerAPI_SendTaskResult(t *testing.T) {
	taskID := uuid.MustParse("113f3a3b-3a0b-7123-8456-426614174000")

	req := &protov1.TaskResultRequest{Id: taskID.String(), TimeExecMs: 50, Result: []byte("fdsfd")}
	reqDTO := models.TaskResult{ID: taskID, TimeExecMS: int(req.TimeExecMs), Result: string(req.Result)}

	errTest := errors.New("err")

	tests := []struct {
		name       string
		expectErr  error
		setupMocks func(t *mocks.MocktaskService, v *mocks.MockvalidatorInterface)
	}{
		{
			name:      "successful",
			expectErr: nil,
			setupMocks: func(t *mocks.MocktaskService, v *mocks.MockvalidatorInterface) {
				t.EXPECT().SaveResult(gomock.Any(), reqDTO.ID, reqDTO.Result, reqDTO.TimeExecMS).Return(nil).Times(1)
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(nil).Times(1)
			},
		},
		{
			name:      "error task not found",
			expectErr: ErrTaskNotFound,
			setupMocks: func(t *mocks.MocktaskService, v *mocks.MockvalidatorInterface) {
				t.EXPECT().SaveResult(gomock.Any(), reqDTO.ID, reqDTO.Result, reqDTO.TimeExecMS).Return(service.ErrTaskNotFound).Times(1)
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(nil).Times(1)
			},
		},
		{
			name:      "error unhandled save task result",
			expectErr: ErrUnhandled,
			setupMocks: func(t *mocks.MocktaskService, v *mocks.MockvalidatorInterface) {
				t.EXPECT().SaveResult(gomock.Any(), reqDTO.ID, reqDTO.Result, reqDTO.TimeExecMS).Return(errTest).Times(1)
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(nil).Times(1)
			},
		},
		{
			name:      "error validate",
			expectErr: status.Error(codes.InvalidArgument, errTest.Error()),
			setupMocks: func(t *mocks.MocktaskService, v *mocks.MockvalidatorInterface) {
				v.EXPECT().StructCtx(gomock.Any(), reqDTO).Return(errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		runner := func(t *testing.T) {
			ctl := gomock.NewController(t)
			a := mocks.NewMockagentService(ctl)
			tk := mocks.NewMocktaskService(ctl)
			h := mocks.NewMockheartbeatService(ctl)
			v := mocks.NewMockvalidatorInterface(ctl)

			tt.setupMocks(tk, v)

			api := newApiServer(a, tk, h, v)
			ctx := context.Background()

			_, err := api.SendTaskResult(ctx, req)
			require.ErrorIs(t, err, tt.expectErr)
		}

		t.Run(tt.name, runner)
	}
}
