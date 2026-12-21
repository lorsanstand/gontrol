package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lorsanstand/gontrol/internal/hub/store"
	gen "github.com/lorsanstand/gontrol/internal/hub/store/postgres/gen"
)

type RefreshTokenRepository struct {
	db *sql.DB
	q  gen.Querier
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db, q: gen.New(db)}
}

func (r *RefreshTokenRepository) CheckExistsTokenByTokenHash(ctx context.Context, tokenHash string) (bool, error) {
	ok, err := r.q.CheckExistsTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, store.ErrNotFound
		}

		return false, fmt.Errorf("select token into DB: %w", err)
	}

	return ok, nil
}

func (r *RefreshTokenRepository) GetTokenByHash(ctx context.Context, tokenHash string)
