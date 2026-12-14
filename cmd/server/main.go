// Package main is the entry point of the Secure Task Management API.
// Running this file starts an HTTP server that the Angular test UI and Postman call.
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"secure-task-management-system/internal/database"
	"secure-task-management-system/internal/handlers"
	"secure-task-management-system/internal/middleware"
	"secure-task-management-system/internal/store"
)

// main creates the Gin router, registers the routes, and starts the server on port 8080.
func main() {
	// gin.Default adds logging and panic recovery middleware.
	router := gin.Default()

	// Connect to MySQL (XAMPP). If this fails, the server stops with a clear message.
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Stores that read and write users and tasks in MySQL.
	userStore := store.NewUserStore(db)
	taskStore := store.NewTaskStore(db)

	// Handlers that use the storage.
	authHandler := handlers.NewAuthHandler(userStore)
	taskHandler := handlers.NewTaskHandler(taskStore)
	adminHandler := handlers.NewAdminHandler(userStore)

	// Health check route: confirms the server is running.
	router.GET("/api/health", healthCheck)

	// Public routes: anyone can register or log in.
	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)

	// Protected routes: every route in this group requires a valid token.
	protected := router.Group("/api")
	protected.Use(middleware.RequireAuth())
	protected.GET("/me", authHandler.Me)

	// Task routes: any logged-in user, with ownership checked inside each handler.
	protected.POST("/tasks", taskHandler.Create)
	protected.GET("/tasks", taskHandler.List)
	protected.GET("/tasks/:id", taskHandler.Get)
	protected.PUT("/tasks/:id", taskHandler.Update)
	protected.DELETE("/tasks/:id", taskHandler.Delete)

	// Admin-only routes: RequireRole runs after RequireAuth and rejects non-admins with 403.
	admin := protected.Group("/admin")
	admin.Use(middleware.RequireRole("admin"))
	admin.GET("/users", adminHandler.ListUsers)

	// Start listening for HTTP requests. log.Fatal stops the program if the server cannot start.
	log.Println("Server running on http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// healthCheck responds with HTTP 200 and a JSON message showing the API is up.
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
