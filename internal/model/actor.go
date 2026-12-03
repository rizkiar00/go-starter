package model

import "github.com/rizkiar00/go-starter/pkg/constant"

// Actor is whoever makes a request: a signed-in user or an anonymous guest.
type Actor struct {
	UserID   string
	Username string
	Role     string
	// IP identifies a guest for per-guest quotas.
	IP string
}

func (a Actor) IsGuest() bool {
	return a.UserID == ""
}

func (a Actor) IsAdmin() bool {
	return !a.IsGuest() && a.Role == constant.RoleAdmin
}
