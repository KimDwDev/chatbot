package dtos

import "github.com/google/uuid"

type SignUpDto struct {
	Email          string `json:"email" validate:"required,email"`
	Password       string `json:"password" validate:"required,min=4,max=16"`
	User_type      string `json:"user_type" validate:"required,oneof=ADMIN USER"`
	Admin_password string `json:"admin_password,omitempty"`
}

type LoginDto struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=4,max=16"`
}

type Sub struct {
	Email     string `json:"email"`
	User_type string `json:"user_type"`
}

type Payload struct {
	User_id uuid.UUID `json:"user_id"`
	Sub     Sub       `json:"sub"`
}
