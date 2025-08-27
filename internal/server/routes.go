package server

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/neilsmahajan/todo-mongo-auth-gin-api/internal/auth"
	"github.com/neilsmahajan/todo-mongo-auth-gin-api/internal/middleware"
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

	// Create or update user in database
	if err := s.db.SaveOrUpdateUserInDB(googleUser); err != nil {
		log.Printf("error updating the database: %v", err)
	}

	// Mint and sign jwt token
	jwtToken, err := auth.CreateJWT(userEmail)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create JWT"})
		return
	}

	// Set JWT as HTTP-only cookie
	c.SetCookie("token", jwtToken, int(time.Hour * 24), "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful", "jwt_token": jwtToken})
}

func (s *Server) ProtectedHandler(c *gin.Context) {
	email, exists := c.Get("user_email")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User email not found in context"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Welcome to the protected area!!!!!", "email": email})
}
