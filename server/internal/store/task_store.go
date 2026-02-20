package store

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"go.uber.org/zap"
)

var ErrNotFound = errors.New("task not found")

// TaskStore defines in-memory task storage operations.
type TaskStore interface {
	GetAll(ctx context.Context) ([]*ludov1.Task, error)
	GetByID(ctx context.Context, id string) (*ludov1.Task, error)
	Create(ctx context.Context, title string) (*ludov1.Task, error)
	Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error)
	Delete(ctx context.Context, id string) error
}

type taskStore struct {
	mu    sync.RWMutex
	tasks map[string]*ludov1.Task
	log   *zap.Logger
}

// NewTaskStore returns a new in-memory TaskStore.
func NewTaskStore(logger *zap.Logger) TaskStore {
	return &taskStore{
		tasks: make(map[string]*ludov1.Task),
		log:   logger,
	}
}

func (s *taskStore) GetAll(ctx context.Context) ([]*ludov1.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*ludov1.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		out = append(out, t)
	}
	s.log.Debug("get_all_tasks", zap.Int("count", len(out)))
	return out, nil
}

func (s *taskStore) GetByID(ctx context.Context, id string) (*ludov1.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	s.log.Debug("get_task", zap.String("task_id", id), zap.Bool("found", ok))
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (s *taskStore) Create(ctx context.Context, title string) (*ludov1.Task, error) {
	id := uuid.New().String()
	task := &ludov1.Task{Id: id, Title: title, Completed: false}
	s.mu.Lock()
	s.tasks[id] = task
	s.mu.Unlock()
	s.log.Debug("create_task", zap.String("task_id", id), zap.String("title", title))
	return task, nil
}

func (s *taskStore) Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.tasks[id]
	if !ok {
		s.log.Debug("update_task_not_found", zap.String("task_id", id))
		return nil, ErrNotFound
	}
	task := &ludov1.Task{Id: id, Title: title, Completed: completed}
	s.tasks[id] = task
	s.log.Debug("update_task", zap.String("task_id", id), zap.String("title", title), zap.Bool("completed", completed))
	return task, nil
}

func (s *taskStore) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.tasks[id]
	delete(s.tasks, id)
	s.log.Debug("delete_task", zap.String("task_id", id), zap.Bool("existed", ok))
	return nil
}
