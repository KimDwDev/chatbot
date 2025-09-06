package dtos

import "github.com/google/uuid"

type UserEventsDto struct {
	Type    string    `json:"type"`
	User_id uuid.UUID `json:"user_id"`
}
