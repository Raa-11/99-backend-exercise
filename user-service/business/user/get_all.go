package user

import (
	"context"
	"user/business"
)

func (d *Dependency) GetAll(ctx context.Context, page int, size int) (business.ListUsersResponse, error) {

	users, err := d.userRepository.GetAll(ctx, page, size)
	if err != nil {
		return business.ListUsersResponse{}, err
	}

	var newList []business.User
	for _, v := range users {
		var newUser business.User
		newUser.ID = v.ID
		newUser.Name = v.Name
		newUser.CreatedAt = v.CreatedAt.UnixMicro()
		newUser.UpdatedAt = v.UpdatedAt.UnixMicro()
		newList = append(newList, newUser)
	}

	return business.ListUsersResponse{
		Result: true,
		Users:  newList,
	}, nil
}
