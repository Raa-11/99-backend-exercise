package presentation

import (
	"net"
	"net/http"
	"user/business"

	"github.com/go-chi/chi/v5"
)

type Presenter struct {
	userService business.UserService
}

type Dependency struct {
	UserService business.UserService
}
type PresenterConfig struct {
	Hostname   string
	Port       string
	Dependency *Dependency
}

func NewPresenter(config PresenterConfig) (*http.Server, error) {
	presenter := &Presenter{
		userService: config.Dependency.UserService,
	}

	r := chi.NewRouter()
	r.Post("/users", presenter.CreateUser)
	r.Get("/users", presenter.GetAllUser)
	r.Get("/users/{id}", presenter.GetByIDUser)

	server := &http.Server{
		Addr:    net.JoinHostPort(config.Hostname, config.Port),
		Handler: r,
	}

	return server, nil
}
