package repository

import (
	"context"
	"time"
)

type UserRepository interface {
	CreateUser(ctx context.Context, params CreateUserParam) (User, error)
	GetAll(ctx context.Context, pageNum, pageSize int) ([]User, error)
	GetByID(ctx context.Context, id int) (User, error)
}
type CreateUserParam struct {
	Name string
}

type User struct {
	ID        int
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
