package user

import (
	"fmt"
	"user/repository"
)

type Config struct {
	UserRepository repository.UserRepository
}

type Dependency struct {
	userRepository repository.UserRepository
}

func NewUserService(config Config) (*Dependency, error) {
	if config.UserRepository == nil {
		return nil, fmt.Errorf("nil user repository")
	}

	return &Dependency{
		userRepository: config.UserRepository,
	}, nil
}
