package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/entities/models"
	"github.com/kimdwan/mari_backend/main_backend/settings"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func CheckEmailAndSaveUser(c context.Context, body *dtos.SignUpDto) (err error) {
	var (
		db         *gorm.DB = settings.DB
		user       models.User
		saltRounds int = 10
		hash       []byte
	)
	result := db.WithContext(c).Where("email = ?", body.Email).First(&user)
	if result.Error != nil {
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			fmt.Println("시스템 오류: ", result.Error.Error())
			return errors.New("데이터 베이스에서 유저를 찾는데 오류가 발생했습니다")
		}
	} else {
		return errors.New("이미 존재하는 이메일 입니다")
	}
	hash, err = bcrypt.GenerateFromPassword([]byte(body.Password), saltRounds)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("비밀번호를 해싱화 하는데 오류가 발생했습니다")
	}

	user.Email = body.Email
	user.Hash = hash
	user.User_type = body.User_type
	result = db.WithContext(c).Create(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("데이터 베이스에 유저를 저장하는데 오류가 발생했습니다")
	}
	return nil

}

func CheckEmailAndPassword(c context.Context, body *dtos.LoginDto, user *models.User) (*dtos.Payload, error) {
	var (
		db      *gorm.DB = settings.DB
		err     error
		payload dtos.Payload
		sub     dtos.Sub
	)
	result := db.WithContext(c).Where("email = ?", body.Email).First(user)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("존재하지 않는 이메일 입니다")
		} else {
			fmt.Println("시스템 오류: ", result.Error.Error())
			return nil, errors.New("데이터 베이스에서 이메일 데이터를 찾다가 오류가 발생했습니다")
		}
	}

	err = bcrypt.CompareHashAndPassword(user.Hash, []byte(body.Password))
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return nil, errors.New("비밀번호가 잘못되었습니다")
	}

	sub.Email = user.Email
	sub.User_type = user.User_type
	payload.User_id = user.User_id
	payload.Sub = sub
	return &payload, nil

}

func MakeAndSaveJwtToken(c context.Context, ctx *gin.Context, payload *dtos.Payload, user *models.User) (err error) {
	var (
		jwt_secret_keys []string = []string{os.Getenv("JWT_ACCESS_SECRET"), os.Getenv("JWT_REFRESH_SECRET")}
		jwt_time_strs   []string = []string{os.Getenv("JWT_ACCESS_TIME"), os.Getenv("JWT_REFRESH_TIME")}
		jwt_times       []int
		jwt_tokens      []string
		db              *gorm.DB = settings.DB
	)
	for _, jwt_time_str := range jwt_time_strs {
		if jwt_time, err := strconv.Atoi(jwt_time_str); err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("JWT 시간을 파싱하는데 오류가 발생했습니다")
		} else {
			jwt_times = append(jwt_times, jwt_time)
		}
	}

	for idx, jwt_secret_key := range jwt_secret_keys {
		var (
			jwt_time  int = jwt_times[idx]
			jwt_token string
		)
		err = MakeJwtToken(jwt_secret_key, jwt_time, payload, &jwt_token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		jwt_tokens = append(jwt_tokens, jwt_token)
	}

	user.Access_token = &jwt_tokens[0]
	user.Refresh_token = &jwt_tokens[1]
	result := db.WithContext(c).Save(&user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("유저를 저장하는데 오류가 발생했습니다")
	}
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", jwt_tokens[0], 60*60*24, "", "", false, true)
	return nil
}

func MakeJwtToken(secret_key string, times int, payload *dtos.Payload, jwt_token *string) (err error) {
	jwt_token_str := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"payload": payload,
		"exp":     time.Now().Add(time.Duration(times) * time.Second).Unix(),
	})

	*jwt_token, err = jwt_token_str.SignedString([]byte(secret_key))
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("jwt 토큰을 생성하는데 오류가 발생했습니다")
	}
	return nil
}
