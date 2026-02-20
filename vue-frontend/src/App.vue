<!-- <script lang="ts">
import HelloWorld from './components/HelloWorld.vue'
import TheWelcome from './components/TheWelcome.vue'
import TodoApp from './components/TodoApp.vue'
</script>

<template>
  <header>
    <img alt="Vue logo" class="logo" src="./assets/logo.svg" width="125" height="125" />

    <div class="wrapper">
      <HelloWorld msg="You did it!" />
    </div>
  </header>

  <main>
    <TheWelcome />
    <TodoApp />
  </main>
</template>

<style scoped>
header {
  line-height: 1.5;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
 -->


 <template>
  <div class="app">
    <!-- Header -->
    <header class="app-header">
      <div class="header-inner">
        <div class="logo">
          <span class="logo-mark">✓</span>
          <h1>Taskflow</h1>
        </div>

        <div class="header-stats">
          <span>{{ activeTasks }} active</span>
          <span class="dot" />
          <span>{{ completedTasks }} done</span>
        </div>

        <button class="btn btn-primary" @click="openCreate">
          <svg viewBox="0 0 20 20" fill="currentColor" width="14" height="14">
            <path fill-rule="evenodd" d="M10 3a1 1 0 011 1v5h5a1 1 0 110 2h-5v5a1 1 0 11-2 0v-5H4a1 1 0 110-2h5V4a1 1 0 011-1z" clip-rule="evenodd" />
          </svg>
          New Task
        </button>
      </div>
    </header>

    <!-- Global error banner -->
    <Transition name="fade">
      <div v-if="globalError" class="error-banner" @click="globalError = null">
        ⚠ {{ globalError }} <span class="dismiss">✕</span>
      </div>
    </Transition>

    <!-- Main content -->
    <main class="app-main">
      <div v-if="loadingTasks" class="skeletons">
        <div v-for="n in 4" :key="n" class="skeleton" />
      </div>

      <TodoList
        v-else
        :tasks="tasks"
        :togglingId="togglingId"
        :deletingId="deletingId"
        @toggle="handleToggle"
        @edit="openEdit"
        @delete="handleDelete"
      />
    </main>

    <!-- Create / Edit modal -->
    <Transition name="fade">
      <TodoForm
        v-if="showForm"
        :task="editingTask"
        :loading="saving"
        @submit="handleFormSubmit"
        @cancel="closeForm"
      />
    </Transition>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue';
import { LudoClient } from './lib/todoApi';
import TodoList from './components/TodoList.vue';
import TodoForm from './components/TodoForm.vue';
import type { Task, TaskPayload } from './types/types';

interface AppData {
  tasks: Task[];
  loadingTasks: boolean;
  saving: boolean;
  togglingId: Task['id'] | null;
  deletingId: Task['id'] | null;
  globalError: string | null;
  showForm: boolean;
  editingTask: Task | null;
}

export default defineComponent({
  name: 'TodoApp',

  components: { TodoList, TodoForm },

  data(): AppData {
    return {
      tasks: [],
      loadingTasks: false,
      saving: false,
      togglingId: null,
      deletingId: null,
      globalError: null,
      showForm: false,
      editingTask: null,
    };
  },

  computed: {
    activeTasks(): number {
      return this.tasks.filter((t) => !t.completed).length;
    },
    completedTasks(): number {
      return this.tasks.filter((t) => t.completed).length;
    },
  },

  created(): void {
    this.fetchTasks();
  },

  methods: {
    async fetchTasks(): Promise<void> {
      this.loadingTasks = true;
      this.globalError = null;
      try {
        this.tasks = await LudoClient.getAll();
      } catch (err) {
        this.globalError = `Failed to load tasks: ${(err as Error).message}`;
      } finally {
        this.loadingTasks = false;
      }
    },

    openCreate(): void {
      this.editingTask = null;
      this.showForm = true;
    },

    openEdit(task: Task): void {
      this.editingTask = task;
      this.showForm = true;
    },

    closeForm(): void {
      this.showForm = false;
      this.editingTask = null;
    },

    async handleFormSubmit(payload: TaskPayload): Promise<void> {
      this.saving = true;
      this.globalError = null;
      try {
        if (this.editingTask) {
          const updated = await LudoClient.update(this.editingTask.id, payload.title, false);
          const idx = this.tasks.findIndex((t) => t.id === this.editingTask!.id);
          if (idx !== -1) this.tasks.splice(idx, 1, updated);
        } else {
          var task = await LudoClient.create(payload.title)
          this.tasks.unshift(task);
        }
        this.closeForm();
      } catch (err) {
        this.globalError = `Could not save task: ${(err as Error).message}`;
      } finally {
        this.showForm = false;
        this.saving = false;
      }
    },

    async handleToggle(task: Task): Promise<void> {
      if (this.togglingId === task.id) return;
      this.togglingId = task.id;
      this.globalError = null;
      try {
        const updated = await LudoClient.update(task.id, task.title, !task.completed);
        const idx = this.tasks.findIndex((t) => t.id === task.id);
        if (idx !== -1) this.tasks.splice(idx, 1, updated);
      } catch (err) {
        this.globalError = `Could not update task: ${(err as Error).message}`;
      } finally {
        this.togglingId = null;
      }
    },

    async handleDelete(task: Task): Promise<void> {
      if (this.deletingId === task.id) return;
      this.deletingId = task.id;
      this.globalError = null;
      try {
        await LudoClient.delete(task.id);
        this.tasks = this.tasks.filter((t) => t.id !== task.id);
      } catch (err) {
        this.globalError = `Could not delete task: ${(err as Error).message}`;
      } finally {
        this.deletingId = null;
      }
    },
  },
});
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=IBM+Plex+Mono:wght@400;500;700&display=swap');
:root {
  --font-display: 'IBM Plex Mono', monospace;
  --font-body:    'IBM Plex Mono', monospace;
}

*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
html, body, #app { height: 100%; }

body {
  background: #fff;
  color: #000;
  font-family: var(--font-body);
  font-size: 13px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
}

.app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  position: sticky;
  top: 0;
  z-index: 50;
  background: #fff;
  border-bottom: 1px solid #000;
}

.header-inner {
  max-width: 680px;
  margin: 0 auto;
  padding: 1rem 1.5rem;
  display: flex;
  align-items: center;
  gap: 1.25rem;
}

.logo {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  flex: 0 0 auto;
}

.logo-mark {
  border: 1px solid #000;
  font-size: 0.75rem;
  font-weight: 700;
  width: 24px;
  height: 24px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.logo h1 {
  font-family: var(--font-display);
  font-size: 0.9rem;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.header-stats {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.75rem;
  color: #666;
  flex: 1;
  letter-spacing: 0.04em;
}

.dot {
  width: 2px;
  height: 2px;
  background: #999;
  border-radius: 50%;
}

.app-main {
  flex: 1;
  max-width: 680px;
  width: 100%;
  margin: 0 auto;
  padding: 2rem 1.5rem;
}

.skeletons { display: flex; flex-direction: column; gap: 1px; }
.skeleton {
  height: 52px;
  background: #f5f5f5;
  border: 1px solid #000;
  animation: shimmer 1.4s infinite;
}
@keyframes shimmer {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.error-banner {
  max-width: 680px;
  margin: 0.75rem auto 0;
  padding: 0.65rem 1.2rem;
  border: 1px solid #000;
  font-size: 0.78rem;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  letter-spacing: 0.02em;
}

.dismiss { font-size: 0.75rem; }

.btn {
  cursor: pointer;
  font-family: var(--font-body);
  font-size: 0.75rem;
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
  transition: background 0.15s, color 0.15s;
}
.btn:active { opacity: 0.7; }

.btn-primary {
  background: #000;
  color: #fff;
  margin-left: auto;
}
.btn-primary:hover { background: #222; }

.fade-enter-active, .fade-leave-active { transition: opacity 0.15s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>