package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("replace_with_strong_secret")

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	// Normally you’d validate user credentials here
	claims := jwt.MapClaims{
		"sub": req.Email,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := token.SignedString(jwtSecret)

	c.JSON(http.StatusOK, gin.H{
		"access_token": s,
		"user":         gin.H{"email": req.Email},
	})
}

func RegisterHandler(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "registered"})
}

func FeedHandler(c *gin.Context) {
	items := []gin.H{
		{"id": 1, "title": "Welcome to Doctogram", "content": "This is a placeholder post."},
	}
	c.JSON(http.StatusOK, items)
}

func CreatePostHandler(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "post created"})
}
