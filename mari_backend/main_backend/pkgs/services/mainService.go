package services

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
)

func ParseAndValidateBody[T dtos.SignUpDto | dtos.LoginDto | dtos.MessageDto](ctx *gin.Context) (*T, error) {
	var (
		body T
		err  error
	)
	err = ctx.ShouldBindJSON(&body)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return nil, errors.New("(json) 클라이언트 폼을 파싱하는데 오류가 발생했습니다")
	}
	validate := validator.New()
	err = validate.Struct(body)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return nil, errors.New("(validate) 클라이언트 폼을 파싱하는데 오류가 발생했습니다")
	}

	return &body, nil
}
