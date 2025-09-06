package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/services"
)

func Logout(ctx *gin.Context) {
	var (
		payload_byte string = ctx.GetString("payload_byte")
		err          error
	)
	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.RemoveTokenAndSendUser(c, ctx, payload_byte)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "로그아웃 되었습니다.",
	})
}

func SendMessage(ctx *gin.Context) {
	var (
		body         *dtos.MessageDto
		payload_byte string = ctx.GetString("payload_byte")
		err          error
	)
	body, err = services.ParseAndValidateBody[dtos.MessageDto](ctx)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.SaveMessage(c, body, payload_byte)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "메세지 보냅니다.",
	})
}

func GetProfile(ctx *gin.Context) {
	var (
		user_id string = ctx.Param("user_id")
		profile dtos.UserProfileDto
		err     error
	)
	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.GetAndSendProfile(c, user_id, &profile)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, profile)

}
