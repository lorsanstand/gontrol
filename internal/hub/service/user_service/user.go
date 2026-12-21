package user_service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/service"
	"github.com/lorsanstand/gontrol/internal/hub/store"
)

type UserService struct {
	log    *slog.Logger
	store  userRepository
	genID  generatorID
	hasher passwordHasher
}

func New(logger *slog.Logger, store userRepository, hash passwordHasher) *UserService {
	return &UserService{log: logger, store: store, genID: uuid.NewV7, hasher: hash}
}

// GetUserByID возвращает пользователя по ID.
// Если у actor нет прав Admin, то возвращается service.ErrPermissionDenied.
// Если пользователь не найден, то возвращается service.ErrUserNotFound.
func (u *UserService) GetUserByID(ctx context.Context, actor modelsHub.User, id uuid.UUID) (*modelsHub.User, error) {
	if !actor.IsAdmin {
		return nil, service.ErrPermissionDenied
	}

	if actor.ID == id {
		return &actor, nil
	}

	user, err := u.store.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(store.ErrNotFound, err) {
			return nil, service.ErrUserNotFound
		}

		return nil, fmt.Errorf("get user from DB: %w", err)
	}

	return user, nil
}

// GetUserByIDWithoutActor возвращает пользователя по ID.
// Если пользователь не найден, то возвращается service.ErrUserNotFound.
// В отличии GetUserByID не проверяет запрашивающего.
// Нужен для внутренних реализаций.
func (u *UserService) GetUserByIDWithoutActor(ctx context.Context, id uuid.UUID) (*modelsHub.User, error) {
	user, err := u.store.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(store.ErrNotFound, err) {
			return nil, service.ErrUserNotFound
		}

		return nil, fmt.Errorf("get user from DB: %w", err)
	}

	return user, nil
}

// GetUserByUsername возвращает пользователя по username.
// Если у actor нет прав Admin, то возвращается service.ErrPermissionDenied.
// Если пользователь не найден, то возвращается service.ErrUserNotFound.
func (u *UserService) GetUserByUsername(ctx context.Context, actor modelsHub.User, username string) (*modelsHub.User, error) {
	if len(username) == 0 {
		return nil, &service.ValidationError{Desc: "username is too short: 0"}
	}

	if !actor.IsAdmin {
		return nil, service.ErrPermissionDenied
	}

	userDB, err := u.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(store.ErrNotFound, err) {
			return nil, service.ErrUserNotFound
		}

		return nil, fmt.Errorf("get user from DB: %w", err)
	}

	user := &modelsHub.User{
		ID:        userDB.ID,
		Username:  userDB.Username,
		IsAdmin:   userDB.IsAdmin,
		CreatedAt: userDB.CreatedAt,
	}

	return user, nil
}

// GetUsers возращает 20 пользователей по смещению.
// Если у actor нет прав Admin, то возвращается service.ErrPermissionDenied.
func (u *UserService) GetUsers(ctx context.Context, actor modelsHub.User, offset int) ([]modelsHub.User, error) {
	if !actor.IsAdmin {
		return nil, service.ErrPermissionDenied
	}

	limit := 20

	users, err := u.store.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get users from DB: %w", err)
	}

	return users, nil
}

// DeleteUser удаляет пользователя
// Если у actor нет прав Admin или пользователь не удаляет сам себя, то возвращается service.ErrPermissionDenied.
func (u *UserService) DeleteUser(ctx context.Context, actor modelsHub.User, id uuid.UUID) error {
	if !actor.IsAdmin && actor.ID != id {
		return service.ErrPermissionDenied
	}

	err := u.store.DeleteUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrChangeData) {
			return service.ErrUserNotFound
		}

		return fmt.Errorf("delete user from DB: %w", err)
	}

	return nil
}

// RegisterUser создает нового пользователя.
// Если пользователь с таким username уже есть возвращает service.ErrUserIsAlreadyExists.
func (u *UserService) RegisterUser(ctx context.Context, newUser modelsHub.RegisterUser) (*modelsHub.User, error) {
	id, err := u.genID()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	passHash, err := u.hasher.HashPassword(newUser.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := modelsHub.UserWithPasswordHash{
		ID:           id,
		Username:     newUser.Username,
		IsAdmin:      false,
		PasswordHash: passHash,
	}

	userDB, err := u.store.CreateUser(ctx, user)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			return nil, service.ErrUserIsAlreadyExists
		}

		return nil, fmt.Errorf("create user from DB: %w", err)
	}

	return userDB, nil
}

// RegisterAdmin создает нового пользователя.
// Если пользователь с таким username уже есть возвращает service.ErrUserIsAlreadyExists.
func (u *UserService) RegisterAdmin(ctx context.Context, newUser modelsHub.RegisterUser) (*modelsHub.User, error) {
	id, err := u.genID()
	if err != nil {
		return nil, fmt.Errorf("generate id: %w", err)
	}

	passHash, err := u.hasher.HashPassword(newUser.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := modelsHub.UserWithPasswordHash{
		ID:           id,
		Username:     newUser.Username,
		IsAdmin:      true,
		PasswordHash: passHash,
	}

	userDB, err := u.store.CreateUser(ctx, user)
	if err != nil {
		if errors.Is(err, store.ErrAlreadyExists) {
			return nil, service.ErrUserIsAlreadyExists
		}

		return nil, fmt.Errorf("create user from DB: %w", err)
	}

	return userDB, nil
}
