package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/middlewares"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/controllers"
)

// 나중에 보안적인 측면 추가 예정
func WebsocketRouter(router *gin.Engine) {
	wsrouter := router.Group("ws")
	wsrouter.Use(middlewares.CorsMiddleware())
	wsrouter.GET("messages/:user_id/:send_id", middlewares.WsAuthMiddleware(), controllers.GetMessages)
	wsrouter.GET("getevents/:admin_id", middlewares.WsAdminCheckMiddleware(), controllers.WsGetUserEvents)
}
