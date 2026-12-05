package in_memory

import (
	"testing"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/store"
	"github.com/stretchr/testify/require"
)

func TestTaskConnStore_NewConn(t *testing.T) {
	s := NewTaskResultStore()
	id := uuid.New()

	ch := s.NewConn(id)

	require.NotNil(t, ch)
	require.Len(t, s.store, 1)
	require.NotNil(t, s.store[id])
}

func TestTaskConnStore_Send(t *testing.T) {
	id := uuid.New()
	result := modelsHub.TaskResult{Result: []byte("completed"), ExecMs: 42}

	tests := []struct {
		name        string
		newConn     bool
		expectedErr error
	}{
		{name: "successful", newConn: true},
		{name: "connection not found", expectedErr: store.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewTaskResultStore()
			var ch <-chan *modelsHub.TaskResult
			if tt.newConn {
				ch = s.NewConn(id)
			}

			err := s.Send(id, result)

			require.ErrorIs(t, err, tt.expectedErr)
			if tt.newConn {
				actual, ok := <-ch
				require.True(t, ok)
				require.Equal(t, &result, actual)
			}
		})
	}
}

func TestTaskConnStore_SendAll(t *testing.T) {
	s := NewTaskResultStore()
	firstID := uuid.New()
	secondID := uuid.New()
	firstConn := s.NewConn(firstID)
	secondConn := s.NewConn(secondID)
	result := modelsHub.TaskResult{Result: []byte("completed"), ExecMs: 42}

	s.SendAll(result)

	for _, ch := range []<-chan *modelsHub.TaskResult{firstConn, secondConn} {
		actual, ok := <-ch
		require.True(t, ok)
		require.Equal(t, &result, actual)
	}
}

func TestTaskConnStore_Close(t *testing.T) {
	id := uuid.New()

	tests := []struct {
		name        string
		newConn     bool
		expectedErr error
	}{
		{name: "successful", newConn: true},
		{name: "connection not found", expectedErr: store.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewTaskResultStore()
			var ch <-chan *modelsHub.TaskResult
			if tt.newConn {
				ch = s.NewConn(id)
			}

			err := s.Close(id)

			require.ErrorIs(t, err, tt.expectedErr)
			if tt.newConn {
				_, ok := <-ch
				require.False(t, ok)
				require.NotContains(t, s.store, id)
			}
		})
	}
}

func TestTaskConnStore_CloseAll(t *testing.T) {
	s := NewTaskResultStore()
	firstConn := s.NewConn(uuid.New())
	secondConn := s.NewConn(uuid.New())

	s.CloseAll()

	for _, ch := range []<-chan *modelsHub.TaskResult{firstConn, secondConn} {
		_, ok := <-ch
		require.False(t, ok)
	}
	require.Empty(t, s.store)
}
