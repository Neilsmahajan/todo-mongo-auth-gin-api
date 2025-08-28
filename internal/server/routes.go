package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/neilsmahajan/todo-mongo-auth-gin-api/internal/auth"
	"github.com/neilsmahajan/todo-mongo-auth-gin-api/internal/database"
	"github.com/neilsmahajan/todo-mongo-auth-gin-api/internal/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	r.GET("/", s.HelloWorldHandler)
	r.GET("/health", s.healthHandler)

	r.GET("/auth/google/login", s.GoogleLoginHandler)
	r.GET("/auth/google/callback", s.GoogleCallbackHandler)

	protected := r.Group("/protected")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("/", s.ProtectedHandler)
	protected.GET("/profile", s.GetProfileHandler)
	protected.GET("/tasks", s.GetAllTasksHandler)
	protected.POST("/tasks", s.AddATaskHandler)
	protected.GET("/tasks/{id}", s.GetATaskHandler)
	protected.PUT("/tasks/{id}", s.UpdateATaskHandler)
	protected.DELETE("/tasks/{id}", s.DeleteATaskHandler)
	protected.PUT("tasks/{id}/complete", s.CompleteATaskHandler)
	protected.PUT("tasks/{id}/uncomplete", s.UncompleteATaskHandler)
	return r
}

func (s *Server) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	c.JSON(http.StatusOK, resp)
}

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, s.db.Health())
}

func (s *Server) GoogleLoginHandler(c *gin.Context) {
	url := auth.GoogleOauthConfig.AuthCodeURL("state-token")
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (s *Server) GoogleCallbackHandler(c *gin.Context) {
	state := c.Query("state")
	if state != "state-token" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
		return
	}

	code := c.Query("code")
	token, err := auth.GoogleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get user info"})
		return
	}

	resp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get user info"})
		return
	}
	defer resp.Body.Close()

	userData, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read user data"})
		return
	}

	var googleUser map[string]any
	json.Unmarshal(userData, &googleUser)
	userEmail := googleUser["email"].(string)

	if err := s.db.SaveOrUpdateUserInDB(googleUser); err != nil {
		log.Printf("database error: %v", err)
	}

	// Mint and sign jwt token
	jwtToken, err := auth.CreateJWT(userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create JWT"})
		return
	}

	// Set JWT as HTTP-only cookie
	c.SetCookie("token", jwtToken, int(time.Hour*24), "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "jwt_token": jwtToken})
}

// Protected routes
func (s *Server) ProtectedHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Welcome to the protected area!!!!!", "email": email})
}

func (s *Server) GetProfileHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	user, err := s.db.GetUserByEmail(userEmail)
	if errors.Is(err, mongo.ErrNoDocuments) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User profile retrieved successfully",
		"user":    user,
	})
}

func (s *Server) GetAllTasksHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	tasks, err := s.db.GetAllTasksInDB(userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (s *Server) AddATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	var input struct {
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newTask := &database.Task{
		Description: input.Description,
		Completed:   false,
		UserEmail:   email.(string),
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}

	if err := s.db.AddATaskInDB(newTask); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
	}

	c.JSON(http.StatusCreated, newTask)
}

func (s *Server) GetATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	taskID := c.Param("id")

	task, err := s.db.GetATaskInDB(taskID, userEmail)
	if err != nil {
		// Check for a bad ID format
		if err.Error() == "invalid task ID format: encoded string is not a valid hex representation" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID format"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve task"})
		return
	}

	// If no task was found (either it doesn't exist or doesn't belong to the user).
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (s *Server) UpdateATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	taskID := c.Param("id")

	var input struct {
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedTask := &database.Task{
		Description: input.Description,
	}

	if err := s.db.UpdateTaskInDB(taskID, userEmail, updatedTask); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found or does not belong to user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	// Fetch and return the updated task
	task, err := s.db.GetATaskInDB(taskID, userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteATaskHandler deletes a single task for the logged-in user.
func (s *Server) DeleteATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	taskID := c.Param("id")

	if err := s.db.DeleteATaskInDB(taskID, userEmail); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found or does not belong to user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// CompleteATaskHandler marks a task as completed.
func (s *Server) CompleteATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	taskID := c.Param("id")

	if err := s.db.UpdateTaskCompletion(taskID, userEmail, true); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found or does not belong to user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete task"})
		return
	}

	// Fetch and return the updated task for confirmation.
	task, err := s.db.GetATaskInDB(taskID, userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UncompleteATaskHandler marks a task as uncompleted.
func (s *Server) UncompleteATaskHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	userEmail := email.(string)

	taskID := c.Param("id")

	if err := s.db.UpdateTaskCompletion(taskID, userEmail, false); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found or does not belong to user"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to uncomplete task"})
		return
	}

	// Fetch and return the updated task for confirmation.
	task, err := s.db.GetATaskInDB(taskID, userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated task"})
		return
	}

	c.JSON(http.StatusOK, task)
}
