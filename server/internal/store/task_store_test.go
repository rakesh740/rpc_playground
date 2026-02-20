package store

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTaskStore_GetAll_Empty(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	s := NewTaskStore(log)

	tasks, err := s.GetAll(ctx)
	require.NoError(t, err)
	assert.Empty(t, tasks)
}

func TestTaskStore_GetAll_NonEmpty(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	s := NewTaskStore(log)
	_, err := s.Create(ctx, "one")
	require.NoError(t, err)
	_, err = s.Create(ctx, "two")
	require.NoError(t, err)

	tasks, err := s.GetAll(ctx)
	require.NoError(t, err)
	require.Len(t, tasks, 2)
	ids := map[string]bool{}
	for _, task := range tasks {
		ids[task.Id] = true
	}
	assert.Len(t, ids, 2)
}

func TestTaskStore_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)

	task, err := store.GetByID(ctx, "nonexistent")
	require.True(t, errors.Is(err, ErrNotFound))
	assert.Nil(t, task)
}

func TestTaskStore_GetByID_Found(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)
	created, err := store.Create(ctx, "found")
	require.NoError(t, err)
	require.NotEmpty(t, created.Id)

	task, err := store.GetByID(ctx, created.Id)
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.Equal(t, created.Id, task.Id)
	assert.Equal(t, "found", task.Title)
	assert.False(t, task.Completed)
}

func TestTaskStore_Create(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)

	task, err := store.Create(ctx, "new task")
	require.NoError(t, err)
	require.NotNil(t, task)
	assert.NotEmpty(t, task.Id)
	assert.Equal(t, "new task", task.Title)
	assert.False(t, task.Completed)

	got, err := store.GetByID(ctx, task.Id)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, task.Id, got.Id)
	assert.Equal(t, "new task", got.Title)
}

func TestTaskStore_Update_NotFound(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)

	updated, err := store.Update(ctx, "nonexistent", "title", true)
	require.True(t, errors.Is(err, ErrNotFound))
	assert.Nil(t, updated)
}

func TestTaskStore_Update_Found(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)
	created, err := store.Create(ctx, "old")
	require.NoError(t, err)

	updated, err := store.Update(ctx, created.Id, "new title", true)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, created.Id, updated.Id)
	assert.Equal(t, "new title", updated.Title)
	assert.True(t, updated.Completed)

	got, _ := store.GetByID(ctx, created.Id)
	require.NotNil(t, got)
	assert.Equal(t, "new title", got.Title)
}

func TestTaskStore_Delete(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)
	created, err := store.Create(ctx, "delete me")
	require.NoError(t, err)

	err = store.Delete(ctx, created.Id)
	require.NoError(t, err)
	got, _ := store.GetByID(ctx, created.Id)
	assert.Nil(t, got)
}

func TestTaskStore_ConcurrentCreate(t *testing.T) {
	ctx := context.Background()
	log := zap.NewNop()
	store := NewTaskStore(log)
	var wg sync.WaitGroup
	n := 20
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, _ = store.Create(ctx, "task")
		}()
	}
	wg.Wait()
	tasks, err := store.GetAll(ctx)
	require.NoError(t, err)
	assert.Len(t, tasks, n)
}
