package user_service

import (
	"context"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
)

type userRepository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (*modelsHub.User, error)
	GetUserByUsername(ctx context.Context, username string) (*modelsHub.UserWithPasswordHash, error)
	GetUsers(ctx context.Context, limit, offset int) ([]modelsHub.User, error)
	DeleteUserByID(ctx context.Context, id uuid.UUID) error
	CreateUser(ctx context.Context, user modelsHub.UserWithPasswordHash) (*modelsHub.User, error)
}

type generatorID func() (uuid.UUID, error)

type passwordHasher interface {
	HashPassword(password string) (string, error)
	VerifyPassword(password, hash string) (bool, error)
}
