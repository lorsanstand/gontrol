package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Username  string
	IsAdmin   bool
	CreatedAt time.Time
}

type UserWithPasswordHash struct {
	User
	PasswordHash string
}

type RegisterUser struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=8,max=30"`
}
