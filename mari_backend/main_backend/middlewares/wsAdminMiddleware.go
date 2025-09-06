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

func WsAdminCheckMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			db       *gorm.DB = settings.DB
			admin_id string   = ctx.Param("admin_id")
			user     models.User
		)

		c, cancel := context.WithTimeout(context.Background(), time.Second*100)
		result := db.WithContext(c).Where("user_id = ?", admin_id).First(&user)
		defer cancel()
		if result.Error != nil {
			fmt.Println("시스템 오류: ", result.Error.Error())
			ctx.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "해당 admin 아이디와 동일한 데이터를 찾는데 오류가 발생했습니다.",
			})
			return
		}

		if user.User_type == "ADMIN" && user.Access_token != nil {
			ctx.Next()
		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "인증에 문제가 있습니다 다시 확인해주시길 바랍니다.",
			})
			return
		}

	}
}
