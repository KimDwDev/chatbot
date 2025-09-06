package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/services"
)

func GetUsers(ctx *gin.Context) {
	var (
		userPaylaodsDtos []dtos.UserPayloadDto
		err              error
	)

	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.GetUserPayload(c, &userPaylaodsDtos)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, userPaylaodsDtos)
}

func CheckEmailAndGetUsers(ctx *gin.Context) {
	var (
		email                     string = ctx.Param("email")
		checkEmailUserPayloadDtos []dtos.UserPayloadDto
		err                       error
	)
	c, cancel := context.WithTimeout(context.Background(), time.Second*100)
	err = services.CheckEmailAndGetUserPayloads(c, email, &checkEmailUserPayloadDtos)
	defer cancel()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, checkEmailUserPayloadDtos)
}
