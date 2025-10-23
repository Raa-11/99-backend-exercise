package user

import (
	"context"
	"fmt"
	"user/business"
	"user/repository"
)

func (d *Dependency) Create(ctx context.Context, name string) (business.UserResponse, error) {

	if name == "" {
		return business.UserResponse{}, fmt.Errorf("name is required")
	}

	user, err := d.userRepository.CreateUser(ctx, repository.CreateUserParam{Name: name})
	if err != nil {
		return business.UserResponse{}, err
	}

	return business.UserResponse{
		Result: true,
		UserService: business.User{
			ID:        user.ID,
			Name:      user.Name,
			CreatedAt: user.CreatedAt.UnixMicro(),
			UpdatedAt: user.UpdatedAt.UnixMicro(),
		},
	}, nil
}
