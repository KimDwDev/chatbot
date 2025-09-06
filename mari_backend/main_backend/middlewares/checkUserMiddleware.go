package middlewares

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
)

func CheckUserMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			payload_byte string = ctx.GetString("payload_byte")
			payload      dtos.Payload
			user_id      string = ctx.Param("user_id")
			err          error
		)
		err = json.Unmarshal([]byte(payload_byte), &payload)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "payload를 역직렬화 하는데 오류가 발생했습니다.",
			})
			return
		}

		if (payload.Sub.User_type == "ADMIN") || (payload.User_id.String() == user_id) {
			ctx.Next()
		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "인증 되지 않은 아이디 입니다.",
			})
			return
		}

	}
}
