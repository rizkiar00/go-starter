package token

import (
	"context"
	"errors"
	"time"

	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"gorm.io/gorm/clause"
)

var ErrRevoked = errors.New("token has been revoked")

type revokedToken struct {
	JTI       string    `gorm:"column:jti;primaryKey"`
	ExpiresAt time.Time `gorm:"column:expires_at"`
}

func (revokedToken) TableName() string {
	return constant.TableRevokedTokens
}

// Blacklist stores the IDs (jti) of logged-out tokens until they expire, so a
// copied token stops working after logout. Expired rows are removed by the
// daily cleanup.
type Blacklist struct {
	db model.Database
}

func NewBlacklist(db model.Database) *Blacklist {
	return &Blacklist{db: db}
}

func (b *Blacklist) Revoke(ctx context.Context, claims Claims) error {
	if b.db == nil || claims.ID == "" || claims.ExpiresAt == nil {
		return nil
	}
	if !claims.ExpiresAt.After(time.Now()) {
		return nil
	}

	return b.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&revokedToken{JTI: claims.ID, ExpiresAt: claims.ExpiresAt.Time}).Error
}

// IsRevoked reports whether the token was logged out. It fails open when the
// database cannot be read; the request then fails on its own database work.
func (b *Blacklist) IsRevoked(ctx context.Context, claims Claims) bool {
	if b.db == nil || claims.ID == "" {
		return false
	}

	var count int64
	err := b.db.WithContext(ctx).Model(&revokedToken{}).Where("jti = ?", claims.ID).Count(&count).Error
	return err == nil && count > 0
}
