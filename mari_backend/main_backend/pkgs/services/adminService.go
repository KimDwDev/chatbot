package services

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/settings"
	"gorm.io/gorm"
)

func GetUserPayload(c context.Context, userPayloaddtos *[]dtos.UserPayloadDto) (err error) {
	var (
		db      *gorm.DB = settings.DB
		userBox []models.User
		wg      sync.WaitGroup
	)
	result := db.WithContext(c).Where("user_type = ?", "USER").Find(&userBox)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("유저들의 정보를 찾는데 오류가 발생했습니다")
	}
	userChannel := make(chan dtos.UserPayloadDto, len(userBox))
	wg.Add(1)
	go GetUserPayloadValue(&wg, userBox, userChannel)

	wg.Wait()
	close(userChannel)
	AddUserBox(&wg, userChannel, userPayloaddtos)
	return nil
}

func GetUserPayloadValue(wg *sync.WaitGroup, userBox []models.User, userChannel chan dtos.UserPayloadDto) {
	defer wg.Done()
	for _, user := range userBox {
		miniUserPayload := dtos.UserPayloadDto{
			Email:   user.Email,
			User_id: user.User_id,
		}
		userChannel <- miniUserPayload
	}
}

func AddUserBox(wg *sync.WaitGroup, userChannel chan dtos.UserPayloadDto, userPayloadDtos *[]dtos.UserPayloadDto) {
	for uc := range userChannel {
		*userPayloadDtos = append(*userPayloadDtos, uc)
	}
}

func CheckEmailAndGetUserPayloads(c context.Context, email string, userPayloads *[]dtos.UserPayloadDto) (err error) {
	var (
		db            *gorm.DB = settings.DB
		userBox       []models.User
		mystery_email string = email + "%"
	)
	result := db.WithContext(c).Where("email LIKE ? AND user_type = ?", mystery_email, "USER").Find(&userBox)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("데이터 베이스에서 해당 이메일에 맞는 유저를 찾는데 오류가 발생했습니다")
	}

	for _, user := range userBox {
		new_user_payloads := dtos.UserPayloadDto{
			Email:   user.Email,
			User_id: user.User_id,
		}
		*userPayloads = append(*userPayloads, new_user_payloads)
	}

	return nil
}
