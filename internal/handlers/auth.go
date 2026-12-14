// Package handlers contains the HTTP handlers that turn requests into actions.
package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"secure-task-management-system/internal/auth"
	"secure-task-management-system/internal/models"
	"secure-task-management-system/internal/store"
)

// AuthHandler groups the auth handlers and the store they use.
type AuthHandler struct {
	users *store.UserStore
}

// NewAuthHandler creates an AuthHandler that uses the given user store.
func NewAuthHandler(users *store.UserStore) *AuthHandler {
	return &AuthHandler{users: users}
}

// registerRequest is the JSON body expected by POST /api/auth/register.
// The binding tags make Gin reject missing or invalid fields with a 400 response.
type registerRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// loginRequest is the JSON body expected by POST /api/auth/login.
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register creates a new user with a hashed password.
// Responds 201 on success, 400 for invalid data or a duplicate email.
func (h *AuthHandler) Register(c *gin.Context) {
	// Read and validate the request body.
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request data"})
		return
	}

	// Normalize the email so "User@Mail.com" and "user@mail.com" count as the same account.
	email := strings.ToLower(strings.TrimSpace(req.Email))

	// Hash the password with bcrypt. The plain-text password is never stored.
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not process request"})
		return
	}

	// New users always get the normal "user" role. Admins are set manually in the database.
	user := &models.User{
		Name:         req.Name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
		CreatedAt:    time.Now(),
	}

	// Save the user; the store rejects an email that is already registered.
	if err := h.users.Create(user); err != nil {
		if err == store.ErrEmailTaken {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}

	// Return the new user. The password hash is excluded by the json:"-" tag.
	c.JSON(http.StatusCreated, user)
}

// Login checks the email and password and returns a signed token.
// Responds 200 with the token on success, 401 for wrong credentials.
func (h *AuthHandler) Login(c *gin.Context) {
	// Read and validate the request body.
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request data"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// Look up the user. Use the same error message for "no such email" and
	// "wrong password" so attackers cannot find out which emails are registered.
	user, found, err := h.users.FindByEmail(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !found {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	// Compare the submitted password with the stored bcrypt hash.
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	// Create a signed token for this user.
	token, err := auth.CreateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// Me returns the logged-in user's own details.
// It is a protected route: the RequireAuth middleware has already checked the token
// and stored the user ID in the context.
func (h *AuthHandler) Me(c *gin.Context) {
	// Read the trusted user ID that the middleware saved.
	userID := c.GetInt64("userID")

	user, found, err := h.users.FindByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something went wrong"})
		return
	}
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}
