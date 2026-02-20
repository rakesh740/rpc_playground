package service

import (
	"context"
	"errors"
	"testing"

	"github.com/rakesh740/ludo/server/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTaskService_GetAll(t *testing.T) {
	ctx, svc := GetService()

	tasks, err := svc.GetAll(ctx)
	require.NoError(t, err)
	assert.Empty(t, tasks)

	_, err = svc.Create(ctx, "a")
	require.NoError(t, err)
	tasks, err = svc.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	assert.Equal(t, "a", tasks[0].Title)
}

func GetService() (context.Context, TaskService) {
	ctx := context.Background()
	log := zap.NewNop()
	svc := NewTaskService(store.NewTaskStore(log), log)
	return ctx, svc
}

func TestTaskService_GetByID_EmptyID(t *testing.T) {
	ctx, svc := GetService()

	task, err := svc.GetByID(ctx, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyID))
	assert.Nil(t, task)

	task, err = svc.GetByID(ctx, "   ")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyID))
	assert.Nil(t, task)
}

func TestTaskService_GetByID_NotFound(t *testing.T) {
	ctx, svc := GetService()

	task, err := svc.GetByID(ctx, "nonexistent")
	require.Error(t, err)
	assert.True(t, errors.Is(err, store.ErrNotFound))
	assert.Nil(t, task)
}

func TestTaskService_GetByID_Found(t *testing.T) {
	ctx, svc := GetService()

	created, err := svc.Create(ctx, "found")
	require.NoError(t, err)

	task, err := svc.GetByID(ctx, created.Id)
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.Equal(t, created.Id, task.Id)
	assert.Equal(t, "found", task.Title)
}

func TestTaskService_Create_EmptyTitle(t *testing.T) {
	ctx, svc := GetService()

	task, err := svc.Create(ctx, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyTitle))
	assert.Nil(t, task)

	task, err = svc.Create(ctx, "   ")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyTitle))
	assert.Nil(t, task)
}

func TestTaskService_Create_Success(t *testing.T) {
	ctx, svc := GetService()

	task, err := svc.Create(ctx, " new task ")
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.NotEmpty(t, task.Id)
	assert.Equal(t, "new task", task.Title)
	assert.False(t, task.Completed)
}

func TestTaskService_Update_EmptyID(t *testing.T) {
	ctx, svc := GetService()

	updated, err := svc.Update(ctx, "", "title", true)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyID))
	assert.Nil(t, updated)
}

func TestTaskService_Update_NotFound(t *testing.T) {
	ctx, svc := GetService()

	updated, err := svc.Update(ctx, "nonexistent", "title", true)
	require.Error(t, err)
	assert.True(t, errors.Is(err, store.ErrNotFound))
	assert.Nil(t, updated)
}

func TestTaskService_Update_Success(t *testing.T) {
	ctx, svc := GetService()

	created, err := svc.Create(ctx, "old")
	require.NoError(t, err)

	updated, err := svc.Update(ctx, created.Id, " new title ", true)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "new title", updated.Title)
	assert.True(t, updated.Completed)
}

func TestTaskService_Delete_EmptyID(t *testing.T) {
	ctx, svc := GetService()

	err := svc.Delete(ctx, "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrEmptyID))
}

func TestTaskService_Delete_Success(t *testing.T) {
	ctx, svc := GetService()
	
	created, err := svc.Create(ctx, "to delete")
	require.NoError(t, err)

	err = svc.Delete(ctx, created.Id)
	require.NoError(t, err)
	_, err = svc.GetByID(ctx, created.Id)
	require.Error(t, err)
	assert.True(t, errors.Is(err, store.ErrNotFound))
}
