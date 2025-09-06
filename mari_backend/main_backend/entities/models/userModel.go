package models

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email     string `gorm:"unique"`
	Hash      []byte
	User_type string    `gorm:"type:varchar(30)"`
	User_id   uuid.UUID `gorm:"unique"`

	First_name *string `gorm:"type:varchar(150)"`
	Last_name  *string `gorm:"type:varchar(200)"`
	Phone      *string `gorm:"type:varchar(100)"`
	Address    *string `gorm:"type:varchar(200)"`
	NickName   *string `gorm:"type:varchar(100)"`

	Access_token  *string `gorm:"unique"`
	Refresh_token *string

	Messages *[]byte
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	u.User_id = uuid.New()
	if u.User_type != "ADMIN" && u.User_type != "USER" {
		return errors.New("유저 타입은 ADMIN 또는 USER만 가능 합니다")
	}
	return nil
}

func (User) TableName() string {
	return "go_users"
}
