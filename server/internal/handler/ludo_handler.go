package handler

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	ludov1 "github.com/rakesh740/ludo/server/gen/ludo/v1"
	"github.com/rakesh740/ludo/server/internal/service"
	"github.com/rakesh740/ludo/server/internal/store"
	"go.uber.org/zap"
)

// LudoServer implements the LudoService Connect RPC handlers.
type LudoServer struct {
	svc service.TaskService
	log *zap.Logger
}

// NewLudoServer returns a new LudoServer.
func NewLudoServer(svc service.TaskService, logger *zap.Logger) *LudoServer {
	return &LudoServer{svc: svc, log: logger}
}

func (s *LudoServer) Greet(
	_ context.Context,
	req *connect.Request[ludov1.GreetRequest],
) (*connect.Response[ludov1.GreetResponse], error) {
	s.log.Debug("Greet", zap.String("name", req.Msg.GetName()))
	res := &ludov1.GreetResponse{
		Greeting: fmt.Sprintf("Hello let's try to ace the interview, %s!", req.Msg.Name),
	}
	return connect.NewResponse(res), nil
}

func (s *LudoServer) GetAllTasks(
	ctx context.Context,
	req *connect.Request[ludov1.GetAllTasksRequest],
) (*connect.Response[ludov1.GetAllTasksResponse], error) {
	s.log.Debug("GetAllTasks")
	tasks, err := s.svc.GetAll(ctx)
	if err != nil {
		s.log.Debug("GetAllTasks_error", zap.Error(err))
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ludov1.GetAllTasksResponse{Tasks: tasks}), nil
}

func (s *LudoServer) GetTask(
	ctx context.Context,
	req *connect.Request[ludov1.GetTaskRequest],
) (*connect.Response[ludov1.Task], error) {
	id := req.Msg.GetId()
	s.log.Debug("GetTask", zap.String("task_id", id))
	task, err := s.svc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		if errors.Is(err, service.ErrEmptyID) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(task), nil
}

func (s *LudoServer) CreateTask(
	ctx context.Context,
	req *connect.Request[ludov1.CreateTaskRequest],
) (*connect.Response[ludov1.Task], error) {
	title := req.Msg.GetTitle()
	s.log.Debug("CreateTask", zap.String("title", title))
	task, err := s.svc.Create(ctx, title)
	if err != nil {
		if errors.Is(err, service.ErrEmptyTitle) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	s.log.Debug("CreateTask_created", zap.String("task_id", task.Id))
	return connect.NewResponse(task), nil
}

func (s *LudoServer) UpdateTask(
	ctx context.Context,
	req *connect.Request[ludov1.UpdateTaskRequest],
) (*connect.Response[ludov1.Task], error) {
	id := req.Msg.GetId()
	s.log.Debug("UpdateTask", zap.String("task_id", id), zap.String("title", req.Msg.GetTitle()), zap.Bool("completed", req.Msg.GetCompleted()))
	task, err := s.svc.Update(ctx, id, req.Msg.GetTitle(), req.Msg.GetCompleted())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		if errors.Is(err, service.ErrEmptyID) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(task), nil
}

func (s *LudoServer) DeleteTask(
	ctx context.Context,
	req *connect.Request[ludov1.DeleteTaskRequest],
) (*connect.Response[ludov1.EmptyResponse], error) {
	id := req.Msg.GetId()
	s.log.Debug("DeleteTask", zap.String("task_id", id))
	err := s.svc.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrEmptyID) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ludov1.EmptyResponse{}), nil
}
