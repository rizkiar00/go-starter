package entity

import (
	"time"

	"github.com/rizkiar00/go-starter/pkg/constant"
)

// UsageEvent is one counted action, such as a Test DB change, a sent email or
// a failed login. Counting rows in a time window enforces the quotas.
type UsageEvent struct {
	EventID   int64     `gorm:"column:event_id;primaryKey;autoIncrement"`
	EventType string    `gorm:"column:event_type"`
	ActorType string    `gorm:"column:actor_type"`
	ActorKey  string    `gorm:"column:actor_key"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime:false;default:now()"`
}

func (UsageEvent) TableName() string {
	return constant.TableUsageEvents
}
