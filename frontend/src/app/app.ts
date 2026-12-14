import { Component, OnInit, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';

import { ApiService, Task, User } from './api.service';

/**
 * App is a simple test screen for the Task Management API.
 * It lets you register, log in, manage tasks, and try admin-only actions,
 * so each assessment test case can be seen working in the browser.
 */
@Component({
  selector: 'app-root',
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App implements OnInit {
  private api = inject(ApiService);

  // Shared state
  readonly statuses = ['Pending', 'In Progress', 'Completed'];
  mode = signal<'login' | 'register'>('login');
  user = signal<User | null>(null);
  message = signal('');
  error = signal('');

  // Login and register form fields
  name = signal('');
  email = signal('');
  password = signal('');

  // Task list and the task form
  tasks = signal<Task[]>([]);
  editingId = signal<number | null>(null);
  taskTitle = signal('');
  taskDescription = signal('');
  taskStatus = signal('Pending');

  // Admin-only data
  users = signal<User[]>([]);

  // Look up one task by ID (used to test access to another user's task)
  lookupId = signal('');
  lookedUp = signal<Task | null>(null);

  ngOnInit(): void {
    // If a token is already saved, reload the logged-in user.
    if (this.api.getToken()) {
      this.loadSession();
    }
  }

  /** Reads the value of an input element from its event. */
  value(event: Event): string {
    return (event.target as HTMLInputElement).value;
  }

  /** Switches between the login and register forms. */
  switchMode(): void {
    this.mode.set(this.mode() === 'login' ? 'register' : 'login');
    this.clearMessages();
  }

  /** Submits the login or register form. */
  submitAuth(): void {
    this.clearMessages();
    if (this.mode() === 'register') {
      this.api.register(this.name(), this.email(), this.password()).subscribe({
        next: () => {
          this.message.set('Account created. You can log in now.');
          this.mode.set('login');
        },
        error: (err) => this.showError(err),
      });
    } else {
      this.api.login(this.email(), this.password()).subscribe({
        next: (res) => {
          this.api.saveToken(res.token);
          this.password.set('');
          this.loadSession();
        },
        error: (err) => this.showError(err),
      });
    }
  }

  /** Loads the logged-in user and their tasks. */
  loadSession(): void {
    this.api.me().subscribe({
      next: (user) => {
        this.user.set(user);
        this.loadTasks();
      },
      error: () => this.logout(), // token invalid or expired: go back to login
    });
  }

  /** Clears the saved token and resets the screen. */
  logout(): void {
    this.api.clearToken();
    this.user.set(null);
    this.tasks.set([]);
    this.users.set([]);
    this.lookedUp.set(null);
    this.resetTaskForm();
    this.clearMessages();
  }

  /** Loads the tasks the backend allows this user to see. */
  loadTasks(): void {
    this.api.getTasks().subscribe({
      next: (tasks) => this.tasks.set(tasks),
      error: (err) => this.showError(err),
    });
  }

  /** Creates a new task, or saves changes to the task being edited. */
  saveTask(): void {
    this.clearMessages();
    const body = {
      title: this.taskTitle(),
      description: this.taskDescription(),
      status: this.taskStatus(),
    };
    const id = this.editingId();

    const request = id === null ? this.api.createTask(body) : this.api.updateTask(id, body);
    request.subscribe({
      next: () => {
        this.message.set(id === null ? 'Task created.' : 'Task updated.');
        this.resetTaskForm();
        this.loadTasks();
      },
      error: (err) => this.showError(err),
    });
  }

  /** Fills the form with an existing task so it can be edited. */
  editTask(task: Task): void {
    this.clearMessages();
    this.editingId.set(task.id);
    this.taskTitle.set(task.title);
    this.taskDescription.set(task.description);
    this.taskStatus.set(task.status);
  }

  /** Leaves edit mode without saving. */
  cancelEdit(): void {
    this.resetTaskForm();
  }

  /** Deletes a task after the user confirms. */
  deleteTask(task: Task): void {
    this.clearMessages();
    if (!window.confirm(`Delete task "${task.title}"?`)) {
      return;
    }
    this.api.deleteTask(task.id).subscribe({
      next: () => {
        this.message.set('Task deleted.');
        this.loadTasks();
      },
      error: (err) => this.showError(err),
    });
  }

  /** Looks up any task by ID. A normal user gets 403 for another user's task. */
  lookupTask(): void {
    this.clearMessages();
    this.lookedUp.set(null);
    const id = Number(this.lookupId());
    if (!Number.isInteger(id) || id <= 0) {
      this.error.set('Enter a valid task ID.');
      return;
    }
    this.api.getTask(id).subscribe({
      next: (task) => this.lookedUp.set(task),
      error: (err) => this.showError(err),
    });
  }

  /** Loads all users. Works only for admins; a normal user gets 403. */
  loadUsers(): void {
    this.clearMessages();
    this.api.getUsers().subscribe({
      next: (users) => this.users.set(users),
      error: (err) => this.showError(err),
    });
  }

  /** Shows the error message returned by the backend. */
  private showError(err: unknown): void {
    const httpErr = err as HttpErrorResponse;
    const backendMessage = httpErr.error?.error;
    this.error.set(backendMessage ? `${httpErr.status}: ${backendMessage}` : `Request failed (${httpErr.status})`);
  }

  private clearMessages(): void {
    this.message.set('');
    this.error.set('');
  }

  private resetTaskForm(): void {
    this.editingId.set(null);
    this.taskTitle.set('');
    this.taskDescription.set('');
    this.taskStatus.set('Pending');
  }
}
