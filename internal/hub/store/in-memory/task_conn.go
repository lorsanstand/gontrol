package in_memory

import (
	"sync"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/store"
)

type TaskConnStore struct {
	mu    sync.RWMutex
	store map[uuid.UUID]chan *modelsHub.TaskResult
}

func NewTaskResultStore() *TaskConnStore {
	return &TaskConnStore{store: make(map[uuid.UUID]chan *modelsHub.TaskResult)}
}

// NewConn создает новое соединения для передачи результата и возвращает канал для передачи результата.
func (t *TaskConnStore) NewConn(id uuid.UUID) <-chan *modelsHub.TaskResult {
	ch := make(chan *modelsHub.TaskResult, 5)

	t.mu.Lock()
	defer t.mu.Unlock()

	t.store[id] = ch

	return ch
}

// Send передает результат по каналу выше.
// Если канала нет, то возвращает store.ErrNotFound.
func (t *TaskConnStore) Send(id uuid.UUID, result modelsHub.TaskResult) error {
	t.mu.RLock()
	defer t.mu.RUnlock()

	ch, ok := t.store[id]
	if !ok {
		return store.ErrNotFound
	}

	ch <- &result
	return nil
}

// SendAll передает результат всем каналам.
func (t *TaskConnStore) SendAll(result modelsHub.TaskResult) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, ch := range t.store {
		ch <- &result
	}
}

// Close закрывает канал по id и удаляет запись о нем.
// Если канала нет, то возвращает store.ErrNotFound.
func (t *TaskConnStore) Close(id uuid.UUID) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	ch, ok := t.store[id]
	if !ok {
		return store.ErrNotFound
	}

	close(ch)
	delete(t.store, id)

	return nil
}

// CloseAll закрывает все каналы и удаляет все записи о них.
func (t *TaskConnStore) CloseAll() {
	t.mu.Lock()
	defer t.mu.Unlock()

	for id, ch := range t.store {
		close(ch)
		delete(t.store, id)
	}
}
