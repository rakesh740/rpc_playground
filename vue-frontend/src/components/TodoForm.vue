<template>
  <div class="todo-form-overlay" @click.self="$emit('cancel')">
    <form class="todo-form" @submit.prevent="handleSubmit">
      <h2 class="form-title">{{ isEditing ? 'Edit Task' : 'New Task' }}</h2>

      <div class="field">
        <label for="title">Title <span class="required">*</span></label>
        <input
          id="title"
          v-model.trim="form.title"
          type="text"
          placeholder="What needs to be done?"
          autocomplete="off"
          required
          ref="titleInput"
        />
        <span v-if="errors.title" class="error">{{ errors.title }}</span>
      </div>

      <div class="field">
        <label for="description">Description</label>
        <textarea
          id="description"
          v-model.trim="form.description"
          placeholder="Add some details (optional)"
          rows="3"
        />
      </div>

      <div class="field">
        <label for="priority">Priority</label>
        <select id="priority" v-model="form.priority">
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
        </select>
      </div>

      <div class="form-actions">
        <button type="button" class="btn btn-ghost" @click="$emit('cancel')">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="loading">
          <span v-if="loading" class="spinner" />
          {{ isEditing ? 'Save Changes' : 'Create Task' }}
        </button>
      </div>
    </form>
  </div>
</template>

<script lang="ts">
import { defineComponent, type PropType } from 'vue';
import type { Task, TaskPayload, Priority } from '../types/types';

interface FormState {
  title: string;
  description: string;
  priority: Priority;
}

interface FormErrors {
  title?: string;
}

export default defineComponent({
  name: 'TodoForm',

  emits: {
    submit: (_payload: TaskPayload) => true,
    cancel: () => true,
  },

  props: {
    task: {
      type: Object as PropType<Task | null>,
      default: null,
    },
    loading: {
      type: Boolean,
      default: false,
    },
  },

  data() {
    return {
      form: {
        title: '',
        description: '',
        priority: 'medium' as Priority,
      } as FormState,
      errors: {} as FormErrors,
    };
  },

  computed: {
    isEditing(): boolean {
      return !!this.task;
    },
  },

  watch: {
    task: {
      immediate: true,
      handler(task: Task | null): void {
        if (task) {
          this.form = {
            title: task.title ?? '',
            description: task.description ?? '',
            priority: task.priority ?? 'medium',
          };
        } else {
          this.resetForm();
        }
      },
    },
  },

  mounted(): void {
    this.$nextTick(() => {
      (this.$refs.titleInput as HTMLInputElement | undefined)?.focus();
    });
  },

  methods: {
    validate(): boolean {
      this.errors = {};
      if (!this.form.title) {
        this.errors.title = 'Title is required.';
      }
      return Object.keys(this.errors).length === 0;
    },

    handleSubmit(): void {
      if (!this.validate()) return;
      this.$emit('submit', { ...this.form });
    },

    resetForm(): void {
      this.form = { title: '', description: '', priority: 'medium' };
      this.errors = {};
    },
  },
});
</script>

<style scoped>
.todo-form-overlay {
  position: fixed;
  inset: 0;
  background: rgba(255, 255, 255, 0.88);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
  padding: 1.5rem;
}

.todo-form {
  background: #fff;
  border: 1px solid #000;
  padding: 2rem;
  width: 100%;
  max-width: 440px;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
}

.form-title {
  font-family: var(--font-display);
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: #000;
  margin: 0;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

label {
  font-size: 0.65rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: #666;
}

.required { color: #000; }

input[type='text'],
textarea,
select {
  background: #fff;
  border: 1px solid #000;
  color: #000;
  font-family: var(--font-body);
  font-size: 0.8rem;
  padding: 0.55rem 0.75rem;
  outline: none;
  width: 100%;
  box-sizing: border-box;
  transition: background 0.1s;
}

input:focus,
textarea:focus,
select:focus { background: #f8f8f8; }

textarea { resize: vertical; }

.error {
  font-size: 0.68rem;
  color: #000;
  font-weight: 700;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  border-top: 1px solid #000;
  padding-top: 1.25rem;
}

.btn {
  cursor: pointer;
  font-family: var(--font-body);
  font-size: 0.7rem;
  font-weight: 700;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  padding: 0.5rem 1rem;
  border: 1px solid #000;
  background: transparent;
  color: #000;
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  transition: background 0.1s, color 0.1s;
}
.btn:active { opacity: 0.7; }
.btn:disabled { opacity: 0.4; cursor: not-allowed; }

.btn-ghost { color: #666; border-color: #ccc; }
.btn-ghost:hover { border-color: #000; color: #000; }

.btn-primary { background: #000; color: #fff; }
.btn-primary:hover:not(:disabled) { background: #222; }

.spinner {
  width: 10px;
  height: 10px;
  border: 1.5px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }
</style>