package user

import (
	"context"
	"fmt"
	"user/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetByID(ctx context.Context, id int) (repository.User, error) {
	tx, err := r.pool.BeginTx(context.Background(), pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return repository.User{}, fmt.Errorf("error begin transaction: %v", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	query := `
		SELECT id, name, created_at, updated_at
		FROM users
		WHERE invoice_id = $1
	`

	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return repository.User{}, err
	}
	defer rows.Close()

	users, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.User])
	if err != nil {
		return repository.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return repository.User{}, err
	}

	return users, nil
}
