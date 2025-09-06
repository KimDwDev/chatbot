package dtos

type MessageDto struct {
	Type    string `json:"type" validate:"required,oneof=BOT USER ADMIN"`
	Message string `json:"message" validate:"required,max=500"`
}

type UserProfileDto struct {
	First_name *string `json:"first_name"`
	Last_name  *string `json:"last_name"`
	Phone      *string `json:"phone"`
	Email      string  `json:"email"`
	Nickname   *string `json:"nickname"`
	Address    *string `json:"address"`
}
