package dtos

import "github.com/google/uuid"

type UserPayloadDto struct {
	Email   string    `json:"email"`
	User_id uuid.UUID `json:"user_id"`
}
