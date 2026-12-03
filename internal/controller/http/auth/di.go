package auth

import (
	authUsecase "github.com/rizkiar00/go-starter/internal/usecase/auth"
	"github.com/rizkiar00/go-starter/pkg/token"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(uc authUsecase.Usecase, tokenService *token.Service, blacklist *token.Blacklist) *Controller {
		return NewController(uc, tokenService, blacklist)
	})
}
