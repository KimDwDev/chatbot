package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/middlewares"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/controllers"
)

func UserRouter(router *gin.Engine) {
	userrouter := router.Group("user")
	userrouter.POST("signup", middlewares.CheckAdminPasswordMiddleware(), controllers.SignUp)
	userrouter.POST("login", controllers.Login)
}
