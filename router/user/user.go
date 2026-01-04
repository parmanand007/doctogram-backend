package user

import (
	"github.com/gin-gonic/gin"
)

func Routes(api *gin.RouterGroup) {

	user := api.Group("/user")
	{
		// user.GET("/:id", handlers.GetUserByID) 
		// user.PUT("/:id", handlers.UpdateUser)
	}
}
