package settings

import (
	"fmt"

	"github.com/kimdwan/mari_backend/main_backend/entities/models"
)

func MigrateDatabase() {
	err := DB.AutoMigrate(&models.User{})
	if err != nil {
		fmt.Println("시스템 오류: ", err.Error())
		panic("데이터 베이스를 마이그레이트 하는데 오류가 발생했습니다")
	}
}
