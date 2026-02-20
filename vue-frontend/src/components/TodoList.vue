<template>
  <section class="todo-list-wrapper">
    <div v-if="tasks.length === 0" class="empty-state">
      <span class="empty-icon">✓</span>
      <p>No tasks yet. Add one to get started.</p>
    </div>

    <TransitionGroup v-else name="list" tag="ul" class="task-list">
      <TodoItem
        v-for="task in tasks"
        :key="task.id"
        :task="task"
        :toggling="togglingId === task.id"
        :deleting="deletingId === task.id"
        @toggle="$emit('toggle', task)"
        @edit="$emit('edit', task)"
        @delete="$emit('delete', task)"
      />
    </TransitionGroup>
  </section>
</template>

<script lang="ts">
import { defineComponent, type PropType } from 'vue';
import type { Task } from '../types/types';
import TodoItem from './TodoItem.vue';

export default defineComponent({
  name: 'TodoList',

  components: { TodoItem },

  emits: {
    toggle: (_task: Task) => true,
    edit:   (_task: Task) => true,
    delete: (_task: Task) => true,
  },

  props: {
    tasks: {
      type: Array as PropType<Task[]>,
      default: (): Task[] => [],
    },
    togglingId: {
      type: [String, Number] as PropType<Task['id'] | null>,
      default: null,
    },
    deletingId: {
      type: [String, Number] as PropType<Task['id'] | null>,
      default: null,
    },
  },
});
</script>

<style scoped>
.todo-list-wrapper {
  display: flex;
  flex-direction: column;
}

.task-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
}

.empty-state {
  text-align: center;
  padding: 4rem 1rem;
  color: #ccc;
  border: 1px solid #000;
}

.empty-icon {
  font-size: 1.5rem;
  display: block;
  margin-bottom: 0.75rem;
}

.empty-state p {
  font-size: 0.75rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.list-enter-active,
.list-leave-active {
  transition: opacity 0.2s ease;
}
.list-enter-from,
.list-leave-to {
  opacity: 0;
}
</style>