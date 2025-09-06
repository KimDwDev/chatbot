package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/middlewares"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/controllers"
)

func AdminRouter(router *gin.Engine) {
	adminrouter := router.Group("admin")
	adminrouter.Use(middlewares.AuthUserMiddleware())
	adminrouter.Use(middlewares.AdminMiddleware())
	adminrouter.GET("getusers", controllers.GetUsers)
	adminrouter.GET("getusers/:email", controllers.CheckEmailAndGetUsers)
}
