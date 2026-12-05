package redis

import (
	"context"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"
)

// Sessions keeps one current login per user, matching the single online socket.
type Sessions struct{}

func (Sessions) Save(ctx context.Context, userID, sessionID string, ttl time.Duration) error {
	return redisClient.Set(ctx, "auth:session:"+userID, sessionID, ttl).Err()
}

func (Sessions) Current(ctx context.Context, userID string) (string, error) {
	value, err := redisClient.Get(ctx, "auth:session:"+userID).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return value, err
}

var removeSession = redis.NewScript(`
if ARGV[1] == '' or redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0
`)

func (Sessions) Remove(ctx context.Context, userID, sessionID string) error {
	return removeSession.Run(ctx, redisClient, []string{"auth:session:" + userID}, sessionID).Err()
}

var consumeCode = redis.NewScript(`
if redis.call('GET', KEYS[1]) ~= ARGV[1] then return 0 end
redis.call('DEL', KEYS[1])
return 1
`)

func ConsumeCode(telephone, code string) (bool, error) {
	value, err := consumeCode.Run(ctx, redisClient, []string{"auth_code_" + telephone}, code).Int()
	return value == 1, err
}

func SaveCode(telephone, code string) (bool, error) {
	return redisClient.SetNX(ctx, "auth_code_"+telephone, code, time.Minute).Result()
}

var incrementWindow = redis.NewScript(`
local attempts = redis.call('INCR', KEYS[1])
if attempts == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
return attempts
`)

func Attempt(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	n, err := incrementWindow.Run(ctx, redisClient, []string{"auth:attempt:" + key}, int(window.Seconds())).Int()
	return n <= limit, err
}
