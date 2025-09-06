package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/middlewares"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/controllers"
)

func AuthRouter(router *gin.Engine) {
	authrouter := router.Group("auth")
	authrouter.Use(middlewares.AuthUserMiddleware())
	authrouter.GET("logout", controllers.Logout)
	authrouter.POST("send/:user_id", middlewares.CheckUserMiddleware(), controllers.SendMessage)
	authrouter.GET("getprofile/:user_id", middlewares.CheckUserMiddleware(), controllers.GetProfile)
}
