// Package attempt counts failed attempts per key (for example failed logins
// per username) and blocks the key once it reaches a limit inside a window.
// It uses Redis when available so every app instance shares the count, and
// falls back to process memory otherwise.
package attempt

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/rizkiar00/go-starter/internal/model"
)

type Limiter struct {
	redis  model.Redis
	prefix string
	max    int
	window time.Duration
	now    func() time.Time

	mutex       sync.Mutex
	local       map[string]*entry
	lastCleanup time.Time
}

type entry struct {
	count     int
	expiresAt time.Time
}

func New(redis model.Redis, prefix string, max int, window time.Duration) *Limiter {
	return &Limiter{
		redis:  redis,
		prefix: prefix,
		max:    max,
		window: window,
		now:    time.Now,
		local:  make(map[string]*entry),
	}
}

// Blocked reports whether key has reached the failure limit. When the shared
// store cannot be read it fails open, so a Redis outage does not block logins.
func (l *Limiter) Blocked(ctx context.Context, key string) bool {
	if l.redis != nil {
		value, err := l.redis.Get(ctx, l.redisKey(key)).Result()
		if err != nil {
			return false
		}
		count, err := strconv.Atoi(value)
		return err == nil && count >= l.max
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	current := l.liveEntry(key)
	return current != nil && current.count >= l.max
}

// RecordFailure adds one failed attempt. The window starts at the first failure.
func (l *Limiter) RecordFailure(ctx context.Context, key string) {
	if l.redis != nil {
		redisKey := l.redisKey(key)
		count, err := l.redis.Incr(ctx, redisKey).Result()
		if err == nil && count == 1 {
			_ = l.redis.Expire(ctx, redisKey, l.window).Err()
		}
		return
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.cleanup()
	current := l.liveEntry(key)
	if current == nil {
		current = &entry{expiresAt: l.now().Add(l.window)}
		l.local[key] = current
	}
	current.count++
}

// Reset clears the failures for key, for example after a successful login.
func (l *Limiter) Reset(ctx context.Context, key string) {
	if l.redis != nil {
		_ = l.redis.Del(ctx, l.redisKey(key)).Err()
		return
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	delete(l.local, key)
}

func (l *Limiter) redisKey(key string) string {
	return l.prefix + ":" + key
}

// liveEntry returns the entry for key, dropping it if its window has passed.
// The caller must hold the mutex.
func (l *Limiter) liveEntry(key string) *entry {
	current, ok := l.local[key]
	if !ok {
		return nil
	}
	if !l.now().Before(current.expiresAt) {
		delete(l.local, key)
		return nil
	}

	return current
}

// cleanup drops expired entries at most once per window so the map cannot
// grow without bound. The caller must hold the mutex.
func (l *Limiter) cleanup() {
	now := l.now()
	if now.Sub(l.lastCleanup) < l.window {
		return
	}
	for key, current := range l.local {
		if !now.Before(current.expiresAt) {
			delete(l.local, key)
		}
	}
	l.lastCleanup = now
}
