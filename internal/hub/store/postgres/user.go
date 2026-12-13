package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/store"
	gen "github.com/lorsanstand/gontrol/internal/hub/store/postgres/gen"
)

type UserRepository struct {
	db *sql.DB
	q  gen.Querier
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db, q: gen.New(db)}
}

// GetUserByID возращает пользователя по ID.
// Если его нет возращает store.ErrNotFound.
func (u *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*modelsHub.User, error) {
	userDB, err := u.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.ErrNotFound
		}

		return nil, fmt.Errorf("select user into DB: %w", err)
	}

	return toUser(userDB)
}

// GetUserByUsername ищет пользователя по Username.
// Если его нет возращает store.ErrNotFound.
func (u *UserRepository) GetUserByUsername(ctx context.Context, username string) (*modelsHub.UserWithPasswordHash, error) {
	userDB, err := u.q.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.ErrNotFound
		}

		return nil, fmt.Errorf("select user into DB: %w", err)
	}

	return toUserWithPasswordHash(userDB)
}

// GetUsers возращает пользователей по лимиту и смещению.
func (u *UserRepository) GetUsers(ctx context.Context, limit, offset int) ([]modelsHub.User, error) {
	req := gen.GetUsersParams{Limit: int32(limit), Offset: int32(offset)}

	usersDB, err := u.q.GetUsers(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("select users into DB: %w", err)
	}

	users := make([]modelsHub.User, 0, len(usersDB))

	for _, userDB := range usersDB {
		user := modelsHub.User{
			ID:        userDB.ID,
			Username:  userDB.Username,
			IsAdmin:   userDB.IsAdmin,
			CreatedAt: userDB.CreatedAt,
		}

		users = append(users, user)
	}

	return users, nil
}

// DeleteUserByID удаляет пользователя по ID.
// Если ничего не удалено возращает store.ErrChangeData.
func (u *UserRepository) DeleteUserByID(ctx context.Context, id uuid.UUID) error {
	result, err := u.q.DeleteUserByID(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user into DB: %w", err)
	}

	return ifChangesInDB(result)
}

// CreateUser создает нового пользователя.
// Если есть пользователь с таким же username возвращается store.ErrAlreadyExists.
func (u *UserRepository) CreateUser(ctx context.Context, user modelsHub.UserWithPasswordHash) (*modelsHub.User, error) {
	req := gen.AddUserParams{
		ID:           user.ID,
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		IsAdmin:      user.IsAdmin,
	}

	userDB, err := u.q.AddUser(ctx, req)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == pgerrcode.UniqueViolation {
				return nil, store.ErrAlreadyExists
			}
		}

		return nil, fmt.Errorf("insert new user into DB: %w", err)
	}

	newUser := modelsHub.User{
		ID:        userDB.ID,
		Username:  userDB.Username,
		IsAdmin:   userDB.IsAdmin,
		CreatedAt: userDB.CreatedAt,
	}

	return &newUser, nil
}

// TODO: Создать команду для повышения в статус админа
