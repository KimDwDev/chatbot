package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/services"
)

func SignUp(ctx *gin.Context) {
	var (
		body_byte string = ctx.GetString("body_byte")
		body      dtos.SignUpDto
		err       error
	)
	err = json.Unmarshal([]byte(body_byte), &body)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "클라이언트 폼을 역직렬화 하는데 오류가 발생했습니다.",
		})
		return
	}

	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.CheckEmailAndSaveUser(c, &body)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "회원가입 되었습니다.",
	})

}

func Login(ctx *gin.Context) {
	var (
		body    *dtos.LoginDto
		payload *dtos.Payload
		user    models.User
		err     error
	)

	body, err = services.ParseAndValidateBody[dtos.LoginDto](ctx)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	payload, err = services.CheckEmailAndPassword(c, body, &user)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	err = services.MakeAndSaveJwtToken(c, ctx, payload, &user)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "로그인 되었습니다.",
		"payload": payload,
	})

}
