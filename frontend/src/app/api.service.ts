import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';

// A user as returned by the Go API. The password hash is never sent.
export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  createdAt: string;
}

// A task as returned by the Go API.
export interface Task {
  id: number;
  title: string;
  description: string;
  status: string;
  createdBy: number;
  createdAt: string;
}

// Key used to store the login token in the browser.
const TOKEN_KEY = 'token';

/**
 * ApiService wraps every call to the Go backend.
 * The paths start with /api; the dev server forwards them to the Go server (see proxy.conf.json).
 * The backend makes all access decisions. This UI only shows results.
 */
@Injectable({ providedIn: 'root' })
export class ApiService {
  private http = inject(HttpClient);

  // Public endpoints
  register(name: string, email: string, password: string): Observable<User> {
    return this.http.post<User>('/api/auth/register', { name, email, password });
  }

  login(email: string, password: string): Observable<{ token: string }> {
    return this.http.post<{ token: string }>('/api/auth/login', { email, password });
  }

  // Protected endpoints: each one sends the saved token in the Authorization header.
  me(): Observable<User> {
    return this.http.get<User>('/api/me', { headers: this.authHeaders() });
  }

  getTasks(): Observable<Task[]> {
    return this.http.get<Task[]>('/api/tasks', { headers: this.authHeaders() });
  }

  getTask(id: number): Observable<Task> {
    return this.http.get<Task>(`/api/tasks/${id}`, { headers: this.authHeaders() });
  }

  createTask(task: { title: string; description: string; status: string }): Observable<Task> {
    return this.http.post<Task>('/api/tasks', task, { headers: this.authHeaders() });
  }

  updateTask(id: number, task: { title: string; description: string; status: string }): Observable<Task> {
    return this.http.put<Task>(`/api/tasks/${id}`, task, { headers: this.authHeaders() });
  }

  deleteTask(id: number): Observable<{ message: string }> {
    return this.http.delete<{ message: string }>(`/api/tasks/${id}`, { headers: this.authHeaders() });
  }

  // Admin-only endpoint: a normal user gets 403.
  getUsers(): Observable<User[]> {
    return this.http.get<User[]>('/api/admin/users', { headers: this.authHeaders() });
  }

  // Token storage helpers
  saveToken(token: string): void {
    localStorage.setItem(TOKEN_KEY, token);
  }

  getToken(): string | null {
    return localStorage.getItem(TOKEN_KEY);
  }

  clearToken(): void {
    localStorage.removeItem(TOKEN_KEY);
  }

  // Builds the Authorization header from the saved token, if one exists.
  private authHeaders(): HttpHeaders {
    const token = this.getToken();
    return token ? new HttpHeaders({ Authorization: `Bearer ${token}` }) : new HttpHeaders();
  }
}
