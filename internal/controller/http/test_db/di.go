package test_db

import (
	testDBUsecase "github.com/rizkiar00/go-starter/internal/usecase/test_db"
	"github.com/rizkiar00/go-starter/pkg/token"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(uc testDBUsecase.Usecase, tokenService *token.Service, blacklist *token.Blacklist) *Controller {
		return NewController(uc, tokenService, blacklist)
	})
}
