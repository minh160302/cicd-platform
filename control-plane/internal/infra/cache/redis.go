package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrKeyNotFound = errors.New("key not found")

// RedisCache implements ICache on top of go-redis/v9.
type RedisCache struct {
	client *redis.Client
}

var _ ICache = (*RedisCache)(nil)

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (r *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrKeyNotFound
	}

	return val, err
}

func (r *RedisCache) Del(ctx context.Context, keys ...string) error {
	return r.client.Del(ctx, keys...).Err()
}

func (r *RedisCache) Publish(ctx context.Context, channel, message string) error {
	return r.client.Publish(ctx, channel, message).Err()
}

func (r *RedisCache) Subscribe(ctx context.Context, channel string) (string, error) {
	sub := r.client.Subscribe(ctx, channel)

	defer func() {
		_ = sub.Close()
	}()

	msg, err := sub.ReceiveMessage(ctx)
	if err != nil {
		return "", err
	}

	if strings.Contains(msg.Payload, "+++") {
		parts := strings.Split(msg.Payload, "+++")
		return parts[0], fmt.Errorf("%s", parts[1])
	} else {
		return msg.Payload, nil
	}
}

func (r *RedisCache) Eval(ctx context.Context, script string, keys []string, args ...any) (any, error) {
	return r.client.Eval(ctx, script, keys, args...).Result()
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}
