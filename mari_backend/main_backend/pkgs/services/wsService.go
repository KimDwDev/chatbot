package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/settings"
	"gorm.io/gorm"
)

func GetWsMessages(c context.Context, user_id string, message_box *[]byte) (err error) {
	var (
		db   *gorm.DB = settings.DB
		user models.User
	)

	result := db.WithContext(c).Where("user_id = ?", user_id).First(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("데이터 베이스에서 유저 아이디에 맞는 데이터를 찾는데 오류가 발생했습니다")
	}
	if user.Messages != nil {
		*message_box = *user.Messages
	}
	return nil
}

func GetWsEvents(c context.Context, user_events *[]dtos.UserEventsDto) (err error) {
	var (
		db    *gorm.DB = settings.DB
		users []models.User
		wg    sync.WaitGroup
	)
	result := db.WithContext(c).Where("user_type = ?", "USER").Find(&users)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("해당 유저의 데이터베이스를 찾는데 오류가 발생했습니다")
	}
	var user_chan_db = make(chan models.User, len(users))
	wg.Add(1)
	go SaveUserEventsChan(&wg, user_chan_db, users)
	wg.Wait()
	close(user_chan_db)
	err = CheckEventUser(user_chan_db, user_events)
	if err != nil {
		return err
	}
	return nil
}

func SaveUserEventsChan(wg *sync.WaitGroup, user_chan_db chan models.User, user_db []models.User) (err error) {
	defer wg.Done()
	for _, user := range user_db {
		user_chan_db <- user
	}
	return nil
}

func CheckEventUser(user_chan_db chan models.User, users *[]dtos.UserEventsDto) (err error) {
	for user_chan := range user_chan_db {
		var user dtos.UserEventsDto
		if user_chan.Access_token != nil {
			user.User_id = user_chan.User_id
			err = CheckJwtToken(*user_chan.Access_token, &user)
			if err != nil {
				fmt.Println("시스템 오류: ", err.Error())
				return errors.New("jwt 토큰을 파싱하는데 오류가 발생했습니다")
			}
		} else {
			user.User_id = user_chan.User_id
			user.Type = "c"
		}
		*users = append(*users, user)
	}
	return nil
}

func CheckJwtToken(jwt_token string, user_event_dto *dtos.UserEventsDto) (err error) {
	var (
		jwt_secret_key string = os.Getenv("JWT_ACCESS_SECRET")
	)
	token, err := jwt.Parse(jwt_token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("jwt 파싱하는 방식이 잘못되었습니다")
		}
		return []byte(jwt_secret_key), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			user_event_dto.Type = "b"
			return nil
		} else {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("jwt 토큰을 파싱하는데 오류가 발생했습니다")
		}
	}
	fmt.Println("흘릴값: ", token)
	user_event_dto.Type = "a"
	return nil
}
