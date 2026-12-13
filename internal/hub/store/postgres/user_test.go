package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	modelsHub "github.com/lorsanstand/gontrol/internal/hub/models"
	"github.com/lorsanstand/gontrol/internal/hub/store"
	gen "github.com/lorsanstand/gontrol/internal/hub/store/postgres/gen"
	"github.com/lorsanstand/gontrol/internal/hub/store/postgres/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newUserRepository(q gen.Querier) *UserRepository {
	return &UserRepository{q: q}
}

func newDummyUser(id uuid.UUID) modelsHub.User {
	return modelsHub.User{
		ID:        id,
		Username:  "username_test",
		IsAdmin:   false,
		CreatedAt: time.Now(),
	}
}

func newDummyUserWithPasswordHash(id uuid.UUID) modelsHub.UserWithPasswordHash {
	return modelsHub.UserWithPasswordHash{
		ID:           id,
		Username:     "username_test",
		PasswordHash: "test_hash",
		IsAdmin:      false,
		CreatedAt:    time.Now(),
	}
}

func TestUserRepository_GetUserByID(t *testing.T) {
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	errTest := errors.New("test_error")
	user := newDummyUser(id)
	userDB := gen.GetUserByIDRow{
		ID:        user.ID,
		Username:  user.Username,
		IsAdmin:   user.IsAdmin,
		CreatedAt: user.CreatedAt,
	}

	tests := []struct {
		name        string
		expectedErr error
		expected    *modelsHub.User
		setupMocks  func(q *mocks.MockQuerier)
	}{
		{
			name:        "successful",
			expectedErr: nil,
			expected:    &user,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByID(gomock.Any(), id).Return(userDB, nil).Times(1)
			},
		},
		{
			name:        "user not found",
			expectedErr: store.ErrNotFound,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByID(gomock.Any(), id).Return(gen.GetUserByIDRow{}, sql.ErrNoRows).Times(1)
			},
		},
		{
			name:        "unexpected error",
			expectedErr: errTest,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByID(gomock.Any(), id).Return(gen.GetUserByIDRow{}, errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		run := func(t *testing.T) {
			ctl := gomock.NewController(t)
			q := mocks.NewMockQuerier(ctl)

			tt.setupMocks(q)

			ctx := context.Background()
			r := newUserRepository(q)

			u, err := r.GetUserByID(ctx, id)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, tt.expected, u)
		}

		t.Run(tt.name, run)
	}
}

func TestUserRepository_GetUserByUsername(t *testing.T) {
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	errTest := errors.New("test_error")
	user := newDummyUserWithPasswordHash(id)
	userDB := gen.User{
		ID:           user.ID,
		Username:     user.Username,
		PasswordHash: user.PasswordHash,
		IsAdmin:      user.IsAdmin,
		CreatedAt:    user.CreatedAt,
	}

	tests := []struct {
		name        string
		expectedErr error
		expected    *modelsHub.UserWithPasswordHash
		setupMocks  func(q *mocks.MockQuerier)
	}{
		{
			name:        "successful",
			expectedErr: nil,
			expected:    &user,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByUsername(gomock.Any(), user.Username).Return(userDB, nil).Times(1)
			},
		},
		{
			name:        "user not found",
			expectedErr: store.ErrNotFound,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByUsername(gomock.Any(), user.Username).Return(gen.User{}, sql.ErrNoRows).Times(1)
			},
		},
		{
			name:        "unexpected error",
			expectedErr: errTest,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUserByUsername(gomock.Any(), user.Username).Return(gen.User{}, errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		run := func(t *testing.T) {
			ctl := gomock.NewController(t)
			q := mocks.NewMockQuerier(ctl)

			tt.setupMocks(q)

			ctx := context.Background()
			r := newUserRepository(q)

			u, err := r.GetUserByUsername(ctx, user.Username)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, tt.expected, u)
		}

		t.Run(tt.name, run)
	}
}

func TestUserRepository_GetUsers(t *testing.T) {
	id1 := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	id2 := uuid.MustParse("019f3a3b-3a0b-7123-8456-426614174000")
	user1 := newDummyUser(id1)
	user2 := newDummyUser(id2)
	users := []modelsHub.User{user1, user2}

	usersDB := make([]gen.GetUsersRow, 0, len(users))
	for _, user := range users {
		userDB := gen.GetUsersRow{
			ID:        user.ID,
			Username:  user.Username,
			IsAdmin:   user.IsAdmin,
			CreatedAt: user.CreatedAt,
		}

		usersDB = append(usersDB, userDB)
	}

	errTest := errors.New("test_error")
	limit := 18
	offset := 2

	tests := []struct {
		name        string
		expectedErr error
		expected    []modelsHub.User
		setupMocks  func(q *mocks.MockQuerier)
	}{
		{
			name:        "successful",
			expectedErr: nil,
			expected:    users,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUsers(gomock.Any(), gen.GetUsersParams{Offset: 2, Limit: 18}).Return(usersDB, nil).Times(1)
			},
		},
		{
			name:        "unexpected error",
			expectedErr: errTest,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().GetUsers(gomock.Any(), gen.GetUsersParams{Offset: 2, Limit: 18}).Return([]gen.GetUsersRow{}, errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		run := func(t *testing.T) {
			ctl := gomock.NewController(t)
			q := mocks.NewMockQuerier(ctl)

			tt.setupMocks(q)

			ctx := context.Background()
			r := newUserRepository(q)

			u, err := r.GetUsers(ctx, limit, offset)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, tt.expected, u)
		}

		t.Run(tt.name, run)
	}
}

func TestUserRepository_DeleteUsers(t *testing.T) {
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	errTest := errors.New("test_error")

	tests := []struct {
		name        string
		expectedErr error
		setupMocks  func(q *mocks.MockQuerier)
	}{
		{
			name:        "successful",
			expectedErr: nil,
			setupMocks: func(q *mocks.MockQuerier) {
				resultMock := sqlResultMock{rows: 1}

				q.EXPECT().DeleteUserByID(gomock.Any(), id).Return(&resultMock, nil)
			},
		},
		{
			name:        "user not deleted",
			expectedErr: store.ErrChangeData,
			setupMocks: func(q *mocks.MockQuerier) {
				resultMock := sqlResultMock{rows: 0}

				q.EXPECT().DeleteUserByID(gomock.Any(), id).Return(&resultMock, nil)
			},
		},
		{
			name:        "unexpected error",
			expectedErr: errTest,
			setupMocks: func(q *mocks.MockQuerier) {
				resultMock := sqlResultMock{rows: 1}

				q.EXPECT().DeleteUserByID(gomock.Any(), id).Return(&resultMock, errTest)
			},
		},
	}

	for _, tt := range tests {
		run := func(t *testing.T) {
			ctl := gomock.NewController(t)
			q := mocks.NewMockQuerier(ctl)

			tt.setupMocks(q)

			ctx := context.Background()
			r := newUserRepository(q)

			err := r.DeleteUserByID(ctx, id)
			require.ErrorIs(t, err, tt.expectedErr)
		}

		t.Run(tt.name, run)
	}
}

func TestUserRepository_CreateUser(t *testing.T) {
	id := uuid.MustParse("018f3a3b-3a0b-7123-8456-426614174000")
	errTest := errors.New("test_error")
	userCreate := newDummyUserWithPasswordHash(id)
	userDB := gen.AddUserRow{
		ID:        userCreate.ID,
		Username:  userCreate.Username,
		IsAdmin:   userCreate.IsAdmin,
		CreatedAt: userCreate.CreatedAt,
	}

	user := modelsHub.User{
		ID:        userCreate.ID,
		Username:  userCreate.Username,
		IsAdmin:   userCreate.IsAdmin,
		CreatedAt: userCreate.CreatedAt,
	}

	arg := gen.AddUserParams{
		ID:           userCreate.ID,
		Username:     userCreate.Username,
		PasswordHash: userCreate.PasswordHash,
		IsAdmin:      userCreate.IsAdmin,
	}

	tests := []struct {
		name        string
		expectedErr error
		expected    *modelsHub.User
		setupMocks  func(q *mocks.MockQuerier)
	}{
		{
			name:        "successful",
			expectedErr: nil,
			expected:    &user,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().AddUser(gomock.Any(), arg).Return(userDB, nil).Times(1)
			},
		},
		{
			name:        "user already exists",
			expectedErr: store.ErrAlreadyExists,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().AddUser(gomock.Any(), arg).Return(gen.AddUserRow{}, &pgconn.PgError{Code: pgerrcode.UniqueViolation}).Times(1)
			},
		},
		{
			name:        "unexpected error",
			expectedErr: errTest,
			expected:    nil,
			setupMocks: func(q *mocks.MockQuerier) {
				q.EXPECT().AddUser(gomock.Any(), arg).Return(gen.AddUserRow{}, errTest).Times(1)
			},
		},
	}

	for _, tt := range tests {
		run := func(t *testing.T) {
			ctl := gomock.NewController(t)
			q := mocks.NewMockQuerier(ctl)

			tt.setupMocks(q)

			ctx := context.Background()
			r := newUserRepository(q)

			u, err := r.CreateUser(ctx, userCreate)
			require.ErrorIs(t, err, tt.expectedErr)
			require.Equal(t, tt.expected, u)
		}

		t.Run(tt.name, run)
	}
}
