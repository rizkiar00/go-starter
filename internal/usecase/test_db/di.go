package test_db

import (
	testDBRepo "github.com/rizkiar00/go-starter/internal/repository/db/test_db"
	"github.com/rizkiar00/go-starter/internal/usecase/test_db/impl"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	return container.Provide(func(repo testDBRepo.Repository) Usecase {
		return impl.New(repo)
	})
}
