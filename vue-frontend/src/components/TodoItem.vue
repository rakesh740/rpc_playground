<template>
  <li class="todo-item" :class="{ completed: task.completed }">
    <!-- Checkbox -->
    <button
      class="check-btn"
      :title="task.completed ? 'Mark incomplete' : 'Mark complete'"
      :disabled="toggling"
      @click="$emit('toggle', task)"
    >
      <svg v-if="task.completed" viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
        <path fill-rule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clip-rule="evenodd" />
      </svg>
    </button>

    <!-- Content -->
    <div class="todo-content">
      <p class="todo-title">{{ task.title }}</p>
      <p v-if="task.description" class="todo-description">{{ task.description }}</p>
    </div>

    <!-- Actions -->
    <div class="todo-actions">
      <button class="icon-btn" title="Edit" @click="$emit('edit', task)">
        <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
          <path d="M13.586 3.586a2 2 0 112.828 2.828l-.793.793-2.828-2.828.793-.793zM11.379 5.793L3 14.172V17h2.828l8.38-8.379-2.83-2.828z" />
        </svg>
      </button>
      <button class="icon-btn" title="Delete" :disabled="deleting" @click="handleDelete">
        <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
          <path fill-rule="evenodd" d="M9 2a1 1 0 00-.894.553L7.382 4H4a1 1 0 000 2v10a2 2 0 002 2h8a2 2 0 002-2V6a1 1 0 100-2h-3.382l-.724-1.447A1 1 0 0011 2H9zM7 8a1 1 0 012 0v6a1 1 0 11-2 0V8zm5-1a1 1 0 00-1 1v6a1 1 0 102 0V8a1 1 0 00-1-1z" clip-rule="evenodd" />
        </svg>
      </button>
    </div>
  </li>
</template>

<script lang="ts">
import { defineComponent, type PropType } from 'vue';
import type { Task } from '../types/types';

export default defineComponent({
  name: 'TodoItem',

  emits: {
    toggle: (_task: Task) => true,
    edit:   (_task: Task) => true,
    delete: (_task: Task) => true,
  },

  props: {
    task: {
      type: Object as PropType<Task>,
      required: true,
    },
    toggling: {
      type: Boolean,
      default: false,
    },
    deleting: {
      type: Boolean,
      default: false,
    },
  },

  methods: {
    handleDelete(): void {
      if (window.confirm(`Delete "${this.task.title}"?`)) {
        this.$emit('delete', this.task);
      }
    },
  },
});
</script>

<style scoped>
.todo-item {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 0.85rem 1rem;
  border: 1px solid #000;
  border-top: none;
  background: #fff;
  list-style: none;
  transition: background 0.1s;
}

.todo-item:first-child { border-top: 1px solid #000; }
.todo-item:hover { background: #f8f8f8; }

.completed .todo-title { text-decoration: line-through; color: #999; }
.completed { opacity: 0.6; }

.check-btn {
  flex-shrink: 0;
  width: 18px;
  height: 18px;
  border: 1px solid #000;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #000;
  margin-top: 1px;
  transition: background 0.1s;
}
.completed .check-btn { background: #000; color: #fff; }
.check-btn:disabled { opacity: 0.4; cursor: not-allowed; }

.todo-content { flex: 1; min-width: 0; }

.todo-title {
  font-size: 0.82rem;
  font-weight: 500;
  color: #000;
  margin: 0;
  word-break: break-word;
  letter-spacing: 0.01em;
}

.todo-description {
  font-size: 0.75rem;
  color: #666;
  margin: 0.2rem 0 0;
  word-break: break-word;
}

.todo-actions {
  display: flex;
  gap: 0.1rem;
  flex-shrink: 0;
  opacity: 0;
  transition: opacity 0.1s;
}
.todo-item:hover .todo-actions { opacity: 1; }

.icon-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 0.25rem;
  color: #999;
  display: flex;
  align-items: center;
  transition: color 0.1s;
}
.icon-btn:hover { color: #000; }
.icon-btn:disabled { opacity: 0.3; cursor: not-allowed; }
</style>