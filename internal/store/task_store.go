package store

import (
	"database/sql"
	"errors"

	"secure-task-management-system/internal/models"
)

// taskColumns lists the columns read for every task, in the order the Scan calls expect.
const taskColumns = "id, title, description, status, created_by, created_at"

// TaskStore reads and writes tasks in the database.
type TaskStore struct {
	db *sql.DB
}

// NewTaskStore creates a TaskStore that uses the given database connection.
func NewTaskStore(db *sql.DB) *TaskStore {
	return &TaskStore{db: db}
}

// Create inserts a new task, sets its ID, and returns the saved task.
func (s *TaskStore) Create(t models.Task) (models.Task, error) {
	result, err := s.db.Exec(
		"INSERT INTO tasks (title, description, status, created_by, created_at) VALUES (?, ?, ?, ?, ?)",
		t.Title, t.Description, t.Status, t.CreatedBy, t.CreatedAt,
	)
	if err != nil {
		return models.Task{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Task{}, err
	}
	t.ID = id
	return t, nil
}

// FindByID returns the task with this ID. The bool is false if no task was found.
func (s *TaskStore) FindByID(id int64) (models.Task, bool, error) {
	var t models.Task
	err := s.db.QueryRow("SELECT "+taskColumns+" FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedBy, &t.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return models.Task{}, false, nil
	}
	if err != nil {
		return models.Task{}, false, err
	}
	return t, true, nil
}

// ListAll returns every task (used by admins).
func (s *TaskStore) ListAll() ([]models.Task, error) {
	return s.queryTasks("SELECT " + taskColumns + " FROM tasks ORDER BY id")
}

// ListByOwner returns only the tasks created by the given user.
func (s *TaskStore) ListByOwner(ownerID int64) ([]models.Task, error) {
	return s.queryTasks("SELECT "+taskColumns+" FROM tasks WHERE created_by = ? ORDER BY id", ownerID)
}

// queryTasks runs a query and reads every returned row into a task list.
func (s *TaskStore) queryTasks(query string, args ...interface{}) ([]models.Task, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedBy, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// Update changes a task's title, description and status.
// The bool is false if no task with that ID exists.
func (s *TaskStore) Update(t models.Task) (bool, error) {
	result, err := s.db.Exec(
		"UPDATE tasks SET title = ?, description = ?, status = ? WHERE id = ?",
		t.Title, t.Description, t.Status, t.ID,
	)
	if err != nil {
		return false, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// Delete removes a task. The bool is false if no task with that ID existed.
func (s *TaskStore) Delete(id int64) (bool, error) {
	result, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
