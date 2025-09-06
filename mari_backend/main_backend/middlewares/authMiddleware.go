package middlewares

import (
	"context"
	"encoding/json"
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
	"gorm.io/gorm"
)

func AuthUserMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var (
			jwt_secret_keys     []string = []string{os.Getenv("JWT_ACCESS_SECRET"), os.Getenv("JWT_REFRESH_SECRET")}
			jwt_access_time_str string   = os.Getenv("JWT_ACCESS_TIME")
			access_token        string
			refresh_token       string
			payload             dtos.Payload
			user                models.User
			counts              int = 0
			err                 error
		)
		access_token, err = ctx.Cookie("Authorization")
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "쿠키에서 jwt 토큰을 가져오는데 오류가 발생했습니다.",
			})
			return
		}
		err = CheckJwtToken(access_token, jwt_secret_keys[0], &payload, &counts)
		if err != nil {
			if counts > 0 {
				fmt.Println("refresh token 인증을 진행합니다")
				c, cancel := context.WithTimeout(context.Background(), time.Second*100)
				err = GetRefreshToken(c, access_token, &refresh_token, &user)
				defer cancel()
				if err != nil {
					ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{
						"error": err.Error(),
					})
					return
				}
				err = CheckJwtToken(refresh_token, jwt_secret_keys[1], &payload, &counts)
				if err != nil {
					ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
						"error": err.Error(),
					})
					return
				}
				err = MakeNewJwtToken(c, ctx, jwt_secret_keys[0], payload, jwt_access_time_str, &user)
				defer cancel()
				if err != nil {
					ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"error": err.Error(),
					})
					return
				}
			} else {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error": err.Error(),
				})
				return
			}
		}
		payload_byte, err := json.Marshal(payload)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "payload를 byte화 하는데 오류가 발생했습니다.",
			})
			return
		}
		ctx.Set("payload_byte", string(payload_byte))
		ctx.Next()

	}
}

func CheckJwtToken(jwt_tokens string, secret_key string, payload *dtos.Payload, counts *int) (err error) {
	token, err := jwt.Parse(jwt_tokens, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("jwt 토큰의 메서드 방식이 문제가 있습니다")
		}
		return []byte(secret_key), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			fmt.Println("토큰의 시간이 만료되었습니다.")
			*counts += 1
			return errors.New("refresh token 인증을 진행합니다")
		} else {
			fmt.Println("시스템 오류: ", err.Error())
			return errors.New("토큰을 가져오는데 오류가 발생했습니다")
		}
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if payload_str, ok := claims["payload"]; ok {
			payload_byte, err := json.Marshal(payload_str)
			if err != nil {
				fmt.Println("시스템 오류: ", err.Error())
				return errors.New("payload를 byte화 하는데 오류가발생했습니다")
			}
			err = json.Unmarshal(payload_byte, payload)
			if err != nil {
				fmt.Println("시스템 오류: ", err.Error())
				return errors.New("(access token) payload를 역직렬화 하는데 오류가 발생했습니다")
			}
		} else {
			return errors.New("payload를 바이트화 하는데 오류가 발생했습니다")
		}
	} else {
		return errors.New("claims를 가져오는데 오류가 발생했습니다")
	}

	return nil
}

func GetRefreshToken(c context.Context, access_token string, refresh_token *string, user *models.User) (err error) {
	var (
		db *gorm.DB = settings.DB
	)
	result := db.WithContext(c).Where("access_token = ?", access_token).First(user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("(refresh token) 데이터베이스에서 access token과 관련된 refresh token을 읽는데 오류가 발생했습니다")
	}
	*refresh_token = *user.Refresh_token
	return nil

}

func MakeNewJwtToken(c context.Context, ctx *gin.Context, secret_key string, payload dtos.Payload, time_str string, user *models.User) (err error) {
	var (
		db *gorm.DB = settings.DB
	)
	time_int, err := strconv.Atoi(time_str)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("시간을 숫자로 파싱하는데 올가 발생했습니다")
	}

	token_str := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"payload": payload,
		"exp":     time.Now().Add(time.Duration(time_int) * time.Second).Unix(),
	})

	new_access_token, err := token_str.SignedString([]byte(secret_key))
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		return errors.New("새로운 jwt 토큰을 생성하는데 오류가 발생했습니다")
	}

	user.Access_token = &new_access_token
	result := db.WithContext(c).Save(user)
	if result.Error != nil {
		fmt.Println("시스템 오류: ", result.Error.Error())
		return errors.New("새로운 jwt 토큰을 유저의 저장하는데 오류가 발생했습니다")
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie("Authorization", new_access_token, 24*60*60, "", "", false, true)

	return nil
}
