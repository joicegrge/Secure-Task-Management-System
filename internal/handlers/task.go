package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"secure-task-management-system/internal/models"
	"secure-task-management-system/internal/store"
)

// TaskHandler groups the task endpoints and the store they use.
type TaskHandler struct {
	tasks *store.TaskStore
}

// NewTaskHandler creates a TaskHandler that uses the given task store.
func NewTaskHandler(tasks *store.TaskStore) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

// taskRequest is the JSON body for creating and updating tasks.
// Title is required. Status is optional; if left out, new tasks start as "Pending"
// and existing tasks keep their current status.
type taskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// Create adds a new task owned by the logged-in user.
// Responds 201 with the new task, or 400 for invalid data.
func (h *TaskHandler) Create(c *gin.Context) {
	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request data"})
		return
	}

	// Use Pending when no status is given; reject any status outside the allowed list.
	status := req.Status
	if status == "" {
		status = models.StatusPending
	}
	if !models.ValidStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	// The owner is always the logged-in user, taken from the token, never from the request body.
	task := models.Task{
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Status:      status,
		CreatedBy:   c.GetInt64("userID"),
		CreatedAt:   time.Now(),
	}
	saved, err := h.tasks.Create(task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}

	c.JSON(http.StatusCreated, saved)
}

// List returns tasks. Admins see every task; normal users see only their own.
// Responds 200 with a JSON list.
func (h *TaskHandler) List(c *gin.Context) {
	userID := c.GetInt64("userID")

	var tasks []models.Task
	var err error
	if c.GetString("role") == "admin" {
		tasks, err = h.tasks.ListAll()
	} else {
		tasks, err = h.tasks.ListByOwner(userID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// Get returns one task by ID.
// Responds 200 with the task, 404 if it does not exist, or 403 if the user may not see it.
func (h *TaskHandler) Get(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, found, err := h.tasks.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if !canAccessTask(c, task) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you do not have permission for this task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// Update changes a task's title, description and status.
// Responds 200 with the updated task, 400 for invalid data, 403 if not allowed, 404 if not found.
func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	// Check that the task exists and that the user is allowed to change it first.
	task, found, err := h.tasks.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if !canAccessTask(c, task) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you do not have permission for this task"})
		return
	}

	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request data"})
		return
	}

	// Keep the current status when none is sent; otherwise validate the new one.
	if req.Status != "" {
		if !models.ValidStatus(req.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
			return
		}
		task.Status = req.Status
	}

	// Apply the changes. The owner and creation time never change.
	task.Title = strings.TrimSpace(req.Title)
	task.Description = req.Description

	// The store returns false if the task was deleted while we were working on it.
	updated, err := h.tasks.Update(task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !updated {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// Delete removes a task.
// Responds 200 on success, 403 if not allowed, 404 if not found.
func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, found, err := h.tasks.FindByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if !canAccessTask(c, task) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you do not have permission for this task"})
		return
	}

	if _, err := h.tasks.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}

// canAccessTask allows admins to access any task, and other users only their own tasks.
// This is the backend check for the ownership rule; the frontend cannot bypass it.
func canAccessTask(c *gin.Context, task models.Task) bool {
	if c.GetString("role") == "admin" {
		return true
	}
	return task.CreatedBy == c.GetInt64("userID")
}

// parseTaskID reads the {id} part of the URL. It responds 400 and returns false if it is not a positive number.
func parseTaskID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return 0, false
	}
	return id, true
}
