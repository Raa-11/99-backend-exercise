package user

import (
	"context"
	"fmt"
	"user/business"
)

func (d *Dependency) GetByIDUser(ctx context.Context, id int) (business.UserResponse, error) {

	if id == 0 {
		return business.UserResponse{}, fmt.Errorf("id is required")
	}

	user, err := d.userRepository.GetByID(ctx, id)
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
