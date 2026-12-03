package auth

import (
	userRepo "github.com/rizkiar00/go-starter/internal/repository/db/user"
	emailRepo "github.com/rizkiar00/go-starter/internal/repository/email"
	"github.com/rizkiar00/go-starter/internal/usecase/auth/impl"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/token"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(cfg config.Config, repo userRepo.Repository, emailRepo emailRepo.Repository, tokenService *token.Service, blacklist *token.Blacklist) Usecase {
		return impl.New(cfg, repo, emailRepo, tokenService, blacklist)
	})
}
