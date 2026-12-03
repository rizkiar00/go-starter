package di

import (
	"github.com/rizkiar00/go-starter/internal/controller/http"
	"github.com/rizkiar00/go-starter/internal/repository"
	"github.com/rizkiar00/go-starter/internal/usecase"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/resource"
	"github.com/rizkiar00/go-starter/pkg/token"
	"go.uber.org/dig"
)

func NewContainer() (*dig.Container, error) {
	container := dig.New()

	registers := []func(*dig.Container) error{
		config.Register,
		resource.Register,
		token.Register,
		repository.Register,
		usecase.Register,
		http.Register,
	}

	for _, register := range registers {
		if err := register(container); err != nil {
			return nil, err
		}
	}

	return container, nil
}
