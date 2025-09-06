package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/kimdwan/mari_backend/main_backend/entities/dtos"
	"github.com/kimdwan/mari_backend/main_backend/pkgs/services"
)

func GetMessages(ctx *gin.Context) {
	var (
		user_id     string = ctx.Param("user_id")
		message_box []byte
		upgrader    = websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		}
	)

	upgrader.CheckOrigin = func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		allowedHosts := strings.Split(os.Getenv("GO_ALLOWED_HOSTS"), ",")
		for _, allowedHost := range allowedHosts {
			if origin == allowedHost {
				return true
			}
		}
		return false
	}

	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "websocket 연결하는데 오류가 발생했습니다.",
		})
		return
	}

	defer conn.Close()
	for {
		c, cancel := context.WithTimeout(context.Background(), time.Second*100)
		err = services.GetWsMessages(c, user_id, &message_box)
		defer cancel()
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": err.Error(),
			})
			return
		}
		err = conn.WriteMessage(websocket.TextMessage, message_box)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusBadGateway, gin.H{
				"error": "웹소켓으로 데이터를 보내는데 오류가 발생했습니다.",
			})
			return
		}
		time.Sleep(time.Duration(1) * time.Second)
	}

}

func WsGetUserEvents(ctx *gin.Context) {
	var (
		allowed_hosts []string = strings.Split(os.Getenv("GO_ALLOWED_HOSTS"), ",")
		upgrader               = websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		}
		user_events []dtos.UserEventsDto
	)
	upgrader.CheckOrigin = func(r *http.Request) bool {
		var origin string = r.Header.Get("Origin")
		for _, allowed_host := range allowed_hosts {
			if allowed_host == origin {
				return true
			}
		}
		return false
	}

	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "websocket을 연결하는데 오류가 발생했습니다.",
		})
		return
	}

	defer conn.Close()
	for {
		c, cancel := context.WithTimeout(context.Background(), time.Second*100)
		err = services.GetWsEvents(c, &user_events)
		defer cancel()
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		user_events_str, err := json.Marshal(user_events)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "직렬화를 하는데 오류가 발생했습니다.",
			})
			return
		}
		err = conn.WriteMessage(websocket.TextMessage, user_events_str)
		if err != nil {
			fmt.Println("시스템 오류: ", err.Error())
			ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "웹소켓에서 데이터를 보내는데 오류가 발생했습니다.",
			})
			return
		}

		time.Sleep(time.Duration(5) * time.Second)
	}

}
