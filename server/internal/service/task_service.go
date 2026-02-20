package service

import (
	"context"
	"errors"
	"strings"

	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"go.uber.org/zap"
)

var (
	ErrEmptyTitle = errors.New("title must be non-empty")
	ErrEmptyID    = errors.New("id must be non-empty")
)

// TaskService provides task business logic and validation.
type TaskService interface {
	GetAll(ctx context.Context) ([]*ludov1.Task, error)
	GetByID(ctx context.Context, id string) (*ludov1.Task, error)
	Create(ctx context.Context, title string) (*ludov1.Task, error)
	Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error)
	Delete(ctx context.Context, id string) error
}

type taskService struct {
	store TaskStore
	log   *zap.Logger
}

// TaskStore is the minimal store interface the service needs.
type TaskStore interface {
	GetAll(ctx context.Context) ([]*ludov1.Task, error)
	GetByID(ctx context.Context, id string) (*ludov1.Task, error)
	Create(ctx context.Context, title string) (*ludov1.Task, error)
	Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error)
	Delete(ctx context.Context, id string) error
}

// NewTaskService returns a new TaskService that uses the given store.
func NewTaskService(s TaskStore, logger *zap.Logger) TaskService {
	return &taskService{store: s, log: logger}
}

func (svc *taskService) GetAll(ctx context.Context) ([]*ludov1.Task, error) {
	svc.log.Debug("service_get_all_tasks")
	return svc.store.GetAll(ctx)
}

func (svc *taskService) GetByID(ctx context.Context, id string) (*ludov1.Task, error) {
	if strings.TrimSpace(id) == "" {
		svc.log.Debug("service_get_by_id_empty_id")
		return nil, ErrEmptyID
	}
	svc.log.Debug("service_get_by_id", zap.String("task_id", id))
	return svc.store.GetByID(ctx, id)
}

func (svc *taskService) Create(ctx context.Context, title string) (*ludov1.Task, error) {
	if strings.TrimSpace(title) == "" {
		svc.log.Debug("service_create_empty_title")
		return nil, ErrEmptyTitle
	}
	svc.log.Debug("service_create_task", zap.String("title", title))
	return svc.store.Create(ctx, strings.TrimSpace(title))
}

func (svc *taskService) Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error) {
	if strings.TrimSpace(id) == "" {
		svc.log.Debug("service_update_empty_id")
		return nil, ErrEmptyID
	}
	svc.log.Debug("service_update_task", zap.String("task_id", id), zap.String("title", title), zap.Bool("completed", completed))
	return svc.store.Update(ctx, id, strings.TrimSpace(title), completed)
}

func (svc *taskService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		svc.log.Debug("service_delete_empty_id")
		return ErrEmptyID
	}
	svc.log.Debug("service_delete_task", zap.String("task_id", id))
	return svc.store.Delete(ctx, id)
}
