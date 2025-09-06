package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/settings"
	"gorm.io/gorm"
)

func WsAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			db      *gorm.DB = settings.DB
			send_id string   = ctx.Param("send_id")
			user    models.User
		)
		c, cancel := context.WithTimeout(context.Background(), time.Second*100)
		result := db.WithContext(c).Where("user_id = ?", send_id).First(&user)
		defer cancel()

		if result.Error != nil {
			fmt.Println("시스템 에러: ", result.Error)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "보낸 url은 잘못되었습니다",
			})
			return
		}

		if user.Access_token != nil && user.Refresh_token != nil {
			ctx.Next()
		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "로그인이 되지 않은 유저입니다.",
			})
			return
		}

	}
}
