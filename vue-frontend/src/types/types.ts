export type Priority = 'low' | 'medium' | 'high';

export interface Task {
  id:  string;
  title: string;
  description?: string;
  priority?: Priority;
  completed: boolean;
  created_at?: string;
}

export interface TaskPayload {
  title: string;
  description?: string;
  priority: Priority;
}

export type TaskPatch = Partial<TaskPayload & { completed: boolean }>;