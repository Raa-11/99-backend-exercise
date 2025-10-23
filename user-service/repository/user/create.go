package user

import (
	"context"
	"time"
	"user/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) CreateUser(ctx context.Context, params repository.CreateUserParam) (repository.User, error) {
	now := time.Now()

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadWrite,
	})
	if err != nil {
		return repository.User{}, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	var user repository.User
	query := `
        INSERT INTO users (name, created_at, updated_at)
        VALUES ($1, $2, $3)
        RETURNING id, name, created_at, updated_at`

	err = tx.QueryRow(ctx, query, params.Name, now, now).
		Scan(&user.ID, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return repository.User{}, err
	}

	if err = tx.Commit(ctx); err != nil {
		return repository.User{}, err
	}

	return user, nil
}
