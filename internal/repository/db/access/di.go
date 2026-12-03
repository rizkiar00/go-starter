package access

import (
	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/internal/repository/db/access/impl"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(db model.Database, redis model.Redis) Repository {
		return impl.New(db, redis)
	})
}
