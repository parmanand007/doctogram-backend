package router

import (
	"doctogram-backend/ent"
	"doctogram-backend/router/auth"

	"github.com/gin-gonic/gin"
)

func SetupRouter(client *ent.Client) *gin.Engine {
	r := gin.New()

	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Inject ent client into request context
	r.Use(func(c *gin.Context) {
		c.Set("db", client)
		c.Next()
	})

	api := r.Group("/api")

	auth.Routes(api)

	return r
}
