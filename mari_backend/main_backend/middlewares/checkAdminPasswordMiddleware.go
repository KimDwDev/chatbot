package middlewares

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/services"
)

func CheckAdminPasswordMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			body           *dtos.SignUpDto
			err            error
			admin_password string = os.Getenv("ADMIN_PASSWORD")
		)
		body, err = services.ParseAndValidateBody[dtos.SignUpDto](ctx)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		if (body.User_type == "USER") || (body.User_type == "ADMIN" && body.Admin_password == admin_password) {
			body_byte, _ := json.Marshal(body)
			ctx.Set("body_byte", string(body_byte))
			ctx.Next()

		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "ADMIN 계정으로 로그인하기 위해서는 정확한 ADMIN 비밀번호가 필요합니다",
			})
			return
		}
	}
}
