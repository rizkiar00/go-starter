package auth

import (
	usageRepo "github.com/rizkiar00/go-starter/internal/repository/db/usage"
	userRepo "github.com/rizkiar00/go-starter/internal/repository/db/user"
	emailRepo "github.com/rizkiar00/go-starter/internal/repository/email"
	"github.com/rizkiar00/go-starter/internal/usecase/auth/impl"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/token"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(cfg config.Config, repo userRepo.Repository, emailRepo emailRepo.Repository, tokenService *token.Service, blacklist *token.Blacklist, usage usageRepo.Repository) Usecase {
		loginAttempts := impl.NewDBLoginAttempts(usage, cfg.Auth.MaxFailedLoginAttempts(), cfg.Auth.LoginLockDuration())
		return impl.New(cfg, repo, emailRepo, tokenService, blacklist, loginAttempts, usage)
	})
}
