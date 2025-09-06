package middlewares

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			payload_byte string = ctx.GetString("payload_byte")
			payload      dtos.Payload
			err          error
		)

		err = json.Unmarshal([]byte(payload_byte), &payload)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "admin의 payload를 바이트 처리하는데 오류가 발생했습니다",
			})
			return
		}

		if payload.Sub.User_type == "ADMIN" {
			ctx.Next()
		} else {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "admin 계정이 아닙니다 다시 로그인 해주세요.",
			})
			return
		}

	}
}
