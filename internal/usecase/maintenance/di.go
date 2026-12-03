package maintenance

import (
	maintenanceRepo "github.com/rizkiar00/go-starter/internal/repository/db/maintenance"
	"github.com/rizkiar00/go-starter/internal/usecase/maintenance/impl"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/sirupsen/logrus"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(cfg config.Config, repo maintenanceRepo.Repository, logger *logrus.Logger) Usecase {
		return impl.New(cfg, repo, logger)
	})
}
