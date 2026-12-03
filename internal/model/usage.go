package model

import "time"

// UsageFilter selects usage events. Empty ActorType or ActorKey match any value.
type UsageFilter struct {
	EventType string
	ActorType string
	ActorKey  string
	Since     time.Time
}

// UsageLimit is a quota: at most Max events matching Filter.
type UsageLimit struct {
	Name   string
	Filter UsageFilter
	Max    int64
}
