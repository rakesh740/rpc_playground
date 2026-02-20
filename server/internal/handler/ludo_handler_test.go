package handler

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"github.com/rakesh740/ludo/server/internal/service"
	"github.com/rakesh740/ludo/server/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// fakeTaskService implements service.TaskService for tests.
type fakeTaskService struct {
	getAll  func(ctx context.Context) ([]*ludov1.Task, error)
	getByID func(ctx context.Context, id string) (*ludov1.Task, error)
	create  func(ctx context.Context, title string) (*ludov1.Task, error)
	update  func(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error)
	delete  func(ctx context.Context, id string) error
}

func (f *fakeTaskService) GetAll(ctx context.Context) ([]*ludov1.Task, error) {
	if f.getAll != nil {
		return f.getAll(ctx)
	}
	return nil, nil
}
func (f *fakeTaskService) GetByID(ctx context.Context, id string) (*ludov1.Task, error) {
	if f.getByID != nil {
		return f.getByID(ctx, id)
	}
	return nil, store.ErrNotFound
}
func (f *fakeTaskService) Create(ctx context.Context, title string) (*ludov1.Task, error) {
	if f.create != nil {
		return f.create(ctx, title)
	}
	return &ludov1.Task{Id: "1", Title: title, Completed: false}, nil
}
func (f *fakeTaskService) Update(ctx context.Context, id, title string, completed bool) (*ludov1.Task, error) {
	if f.update != nil {
		return f.update(ctx, id, title, completed)
	}
	return &ludov1.Task{Id: id, Title: title, Completed: completed}, nil
}
func (f *fakeTaskService) Delete(ctx context.Context, id string) error {
	if f.delete != nil {
		return f.delete(ctx, id)
	}
	return nil
}

func TestLudoServer_Greet(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{}, log)
	ctx := context.Background()

	res, err := svc.Greet(ctx, connect.NewRequest(&ludov1.GreetRequest{Name: "world"}))
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "Hello let's try to ace the interview, world!", res.Msg.Greeting)
}

func TestLudoServer_GetAllTasks(t *testing.T) {
	log := zap.NewNop()
	tasks := []*ludov1.Task{{Id: "1", Title: "one", Completed: false}}
	svc := NewLudoServer(&fakeTaskService{
		getAll: func(context.Context) ([]*ludov1.Task, error) { return tasks, nil },
	}, log)
	ctx := context.Background()

	res, err := svc.GetAllTasks(ctx, connect.NewRequest(&ludov1.GetAllTasksRequest{}))
	require.NoError(t, err)
	require.Len(t, res.Msg.Tasks, 1)
	assert.Equal(t, "1", res.Msg.Tasks[0].Id)
	assert.Equal(t, "one", res.Msg.Tasks[0].Title)
}

func TestLudoServer_GetTask_Success(t *testing.T) {
	log := zap.NewNop()
	task := &ludov1.Task{Id: "x", Title: "found", Completed: true}
	svc := NewLudoServer(&fakeTaskService{
		getByID: func(_ context.Context, id string) (*ludov1.Task, error) {
			if id == "x" {
				return task, nil
			}
			return nil, store.ErrNotFound
		},
	}, log)
	ctx := context.Background()

	res, err := svc.GetTask(ctx, connect.NewRequest(&ludov1.GetTaskRequest{Id: "x"}))
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "x", res.Msg.Id)
	assert.Equal(t, "found", res.Msg.Title)
	assert.True(t, res.Msg.Completed)
}

func TestLudoServer_GetTask_NotFound(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		getByID: func(context.Context, string) (*ludov1.Task, error) { return nil, store.ErrNotFound },
	}, log)
	ctx := context.Background()

	res, err := svc.GetTask(ctx, connect.NewRequest(&ludov1.GetTaskRequest{Id: "nonexistent"}))
	require.Error(t, err)
	assert.Nil(t, res)
	var connectErr *connect.Error
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, connect.CodeNotFound, connectErr.Code())
}

func TestLudoServer_GetTask_EmptyID(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		getByID: func(context.Context, string) (*ludov1.Task, error) { return nil, service.ErrEmptyID },
	}, log)
	ctx := context.Background()

	res, err := svc.GetTask(ctx, connect.NewRequest(&ludov1.GetTaskRequest{Id: ""}))
	require.Error(t, err)
	assert.Nil(t, res)
	var connectErr *connect.Error
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, connect.CodeInvalidArgument, connectErr.Code())
}

func TestLudoServer_CreateTask_Success(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		create: func(_ context.Context, title string) (*ludov1.Task, error) {
			return &ludov1.Task{Id: "new-id", Title: title, Completed: false}, nil
		},
	}, log)
	ctx := context.Background()

	res, err := svc.CreateTask(ctx, connect.NewRequest(&ludov1.CreateTaskRequest{Title: "new task"}))
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "new-id", res.Msg.Id)
	assert.Equal(t, "new task", res.Msg.Title)
	assert.False(t, res.Msg.Completed)
}

func TestLudoServer_CreateTask_EmptyTitle(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		create: func(context.Context, string) (*ludov1.Task, error) { return nil, service.ErrEmptyTitle },
	}, log)
	ctx := context.Background()

	res, err := svc.CreateTask(ctx, connect.NewRequest(&ludov1.CreateTaskRequest{Title: ""}))
	require.Error(t, err)
	assert.Nil(t, res)
	var connectErr *connect.Error
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, connect.CodeInvalidArgument, connectErr.Code())
}

func TestLudoServer_UpdateTask_Success(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		update: func(_ context.Context, id, title string, completed bool) (*ludov1.Task, error) {
			return &ludov1.Task{Id: id, Title: title, Completed: completed}, nil
		},
	}, log)
	ctx := context.Background()

	res, err := svc.UpdateTask(ctx, connect.NewRequest(&ludov1.UpdateTaskRequest{Id: "u", Title: "updated", Completed: true}))
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, "u", res.Msg.Id)
	assert.Equal(t, "updated", res.Msg.Title)
	assert.True(t, res.Msg.Completed)
}

func TestLudoServer_UpdateTask_NotFound(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		update: func(context.Context, string, string, bool) (*ludov1.Task, error) { return nil, store.ErrNotFound },
	}, log)
	ctx := context.Background()

	res, err := svc.UpdateTask(ctx, connect.NewRequest(&ludov1.UpdateTaskRequest{Id: "x", Title: "t", Completed: false}))
	require.Error(t, err)
	assert.Nil(t, res)
	var connectErr *connect.Error
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, connect.CodeNotFound, connectErr.Code())
}

func TestLudoServer_DeleteTask_Success(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		delete: func(context.Context, string) error { return nil },
	}, log)
	ctx := context.Background()

	res, err := svc.DeleteTask(ctx, connect.NewRequest(&ludov1.DeleteTaskRequest{Id: "d"}))
	require.NoError(t, err)
	require.NotNil(t, res)
}

func TestLudoServer_DeleteTask_EmptyID(t *testing.T) {
	log := zap.NewNop()
	svc := NewLudoServer(&fakeTaskService{
		delete: func(context.Context, string) error { return service.ErrEmptyID },
	}, log)
	ctx := context.Background()

	res, err := svc.DeleteTask(ctx, connect.NewRequest(&ludov1.DeleteTaskRequest{Id: ""}))
	require.Error(t, err)
	assert.Nil(t, res)
	var connectErr *connect.Error
	require.True(t, errors.As(err, &connectErr))
	assert.Equal(t, connect.CodeInvalidArgument, connectErr.Code())
}
