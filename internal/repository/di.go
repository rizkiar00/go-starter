package repository

import (
	dbrepo "github.com/rizkiar00/go-starter/internal/repository/db"
	emailrepo "github.com/rizkiar00/go-starter/internal/repository/email"
	"go.uber.org/dig"
)

func Register(container *dig.Container) error {
	if err := dbrepo.Register(container); err != nil {
		return err
	}

	return emailrepo.Register(container)
}
