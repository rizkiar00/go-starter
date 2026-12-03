package test_db

import (
	testDBRepo "github.com/rizkiar00/go-starter/internal/repository/db/test_db"
	usageRepo "github.com/rizkiar00/go-starter/internal/repository/db/usage"
	"github.com/rizkiar00/go-starter/internal/usecase/maintenance"
	"github.com/rizkiar00/go-starter/internal/usecase/test_db/impl"
	"github.com/rizkiar00/go-starter/pkg/config"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(cfg config.Config, repo testDBRepo.Repository, usage usageRepo.Repository, cleanup maintenance.Usecase) Usecase {
		return impl.New(cfg, repo, usage, cleanup)
	})
}
