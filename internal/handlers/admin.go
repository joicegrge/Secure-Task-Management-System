package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"secure-task-management-system/internal/store"
)

// AdminHandler groups the admin-only endpoints.
type AdminHandler struct {
	users *store.UserStore
}

// NewAdminHandler creates an AdminHandler that uses the given user store.
func NewAdminHandler(users *store.UserStore) *AdminHandler {
	return &AdminHandler{users: users}
}

// ListUsers returns all registered users. Only admins can reach this route,
// because the RequireRole("admin") middleware runs first.
// Responds 200 with a JSON list; password hashes are never included.
func (h *AdminHandler) ListUsers(c *gin.Context) {
	users, err := h.users.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	c.JSON(http.StatusOK, users)
}
