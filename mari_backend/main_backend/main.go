package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/middlewares"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/routes"
	"github.com/kimdwan/mari_backend/main_backend/settings"
)

func init() {
	settings.LoadDotenv()
	settings.LoadDatabase()
	settings.MigrateDatabase()
}

func main() {
	var port string = os.Getenv("GO_PORT")
	if port == "" {
		panic("환경변수에 포트 번호를 입력하지 않았습니다.")
	}
	router := gin.Default()
	router.Use(gin.Logger())
	router.Use(middlewares.CorsMiddleware())
	routes.UserRouter(router)
	routes.AuthRouter(router)
	routes.AdminRouter(router)
	routes.WebsocketRouter(router)
	router.Run(port)
}
