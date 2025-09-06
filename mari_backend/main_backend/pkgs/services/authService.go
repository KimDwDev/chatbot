package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/settings"
	"gorm.io/gorm"
)

func RemoveTokenAndSendUser(c context.Context, ctx *gin.Context, payload_byte string) (err error) {
	var (
		db      *gorm.DB = settings.DB
		payload dtos.Payload
		user    models.User
	)

	err = json.Unmarshal([]byte(payload_byte), &payload)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("payload를 파싱하는데 오류가 발생했습니다")
	}

	result := db.WithContext(c).Where("user_id = ?", payload.User_id).First(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("user를 데이터 베이스에서 찾는데 오류가 발생했습니다")
	}

	user.Access_token = nil
	user.Refresh_token = nil

	result = db.WithContext(c).Save(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("유저의 정보를 찾는데 오류가 발생했습니다")
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", "", 24*60*60, "", "", false, true)
	return nil
}

func SaveMessage(c context.Context, body *dtos.MessageDto, payload_byte string) (err error) {
	var (
		db                   *gorm.DB = settings.DB
		payload              dtos.Payload
		user                 models.User
		origin_message_box   []dtos.MessageDto
		new_message_box      []dtos.MessageDto
		new_message_box_byte []byte
	)

	err = json.Unmarshal([]byte(payload_byte), &payload)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("payload를 역직렬화 하는데 오류가 발생했습니다")
	}

	result := db.WithContext(c).Where("email = ?", payload.Sub.Email).First(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("(메세지 보내기) email을 찾는데 오류가 발생했습니다")
	}
	if user.Messages == nil {
		new_message_box = []dtos.MessageDto{*body}
		new_message_box_byte, err = json.Marshal(new_message_box)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("새로운 데이터를 저장하는데 오류가 발생했습니다")
		}
		user.Messages = &new_message_box_byte
		result = db.WithContext(c).Save(&user)
		if result.Error != nil {
			fmt.Println("시스템 오류: ", result.Error.Error())
			return errors.New("유저의 메세지를 저장하는데 오류가 발생했습니다")
		}
	} else {
		err = json.Unmarshal(*user.Messages, &origin_message_box)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("유저의 메세지 박스를 역직렬화 하는데 오류가 발생했습니다")
		}

		origin_message_box = append(origin_message_box, *body)
		new_message_box_byte, err = json.Marshal(origin_message_box)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("message 박스를 역직렬화 하는데 오류가 발생했습니다")
		}

		user.Messages = &new_message_box_byte
		result = db.WithContext(c).Save(&user)
		if result.Error != nil {
			fmt.Println("시스템 오류: ", result.Error.Error())
			return errors.New("유저 정보를 저장하는데 오류가 발생했습니다")
		}
	}
	return nil
}

func GetAndSendProfile(c context.Context, user_id string, profile *dtos.UserProfileDto) (err error) {
	var (
		db   *gorm.DB = settings.DB
		user models.User
	)
	result := db.WithContext(c).Where("user_id = ?", user_id).First(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("데이터 베이스에서 유저의 정보를 찾는데 오류가 발생했습니다")
	}
	profile.First_name = user.First_name
	profile.Last_name = user.Last_name
	profile.Phone = user.Phone
	profile.Email = user.Email
	profile.Nickname = user.NickName
	profile.Address = user.Address
	return nil
}
