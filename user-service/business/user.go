package business

import "context"

type UserService interface {
	Create(ctx context.Context, name string) (UserResponse, error)
	GetAll(ctx context.Context, page int, size int) (ListUsersResponse, error)
	GetByIDUser(ctx context.Context, id int) (UserResponse, error)
}

type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type ListUsersResponse struct {
	Result bool   `json:"result"`
	Users  []User `json:"users"`
}

type UserResponse struct {
	Result      bool `json:"result"`
	UserService User `json:"user-service"`
}
