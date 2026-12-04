package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/redis/go-redis/v9"
)

var incrementScript = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])
	if count == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end
	return count
`)

type Limiter struct {
	Redis  *redis.Client
	Limit  int64
	Window time.Duration
}

func (l *Limiter) Allow(ctx context.Context, userID uuid.UUID) (bool, error) {

	if l.Limit <= 0 {
		return false, errors.New("rate limit must be positive")
	}

	seconds := int64(l.Window / time.Second)
	if seconds <= 0 {
		return false, errors.New("window must be at least one second")
	}

	key := fmt.Sprintf("rate:ai:user:%s", userID)

	count, err := incrementScript.Run(ctx, l.Redis, []string{key}, seconds).Int64()
	if err != nil {
		return false, fmt.Errorf("increment rate limit: %w", err)
	}

	return count <= l.Limit, nil
}
