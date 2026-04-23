package cache

import (
	"context"
	"time"
)

// ICache abstracts every Redis operation the pipeline executor needs.
type ICache interface {
	// Set writes a key with an optional TTL (0 = no expiry).
	//  • pipeline:{repo}:{branch}:{pipeline} -> commit_sha
	//  • exec:{repo}:{sha}:{pipeline}       -> success/cancelled
	Set(ctx context.Context, key, value string, ttl time.Duration) error

	// Get reads a key's value.
	//  • exec:{repo}:{sha}:{pipeline}       -> status / cached result
	//  • pipeline:{repo}:{branch}:{pipeline} -> commit_sha (latest check)
	Get(ctx context.Context, key string) (string, error)

	// Del removes one or more keys.
	Del(ctx context.Context, keys ...string) error

	// Publish sends a message to a Redis Pub/Sub channel.
	//  • done:{repo}:{sha}:{pipeline} -> final status payload
	Publish(ctx context.Context, channel, message string) error

	// Subscribe blocks until a message arrives on the given channel
	// or the context is cancelled. Used by the ATTACH path so a
	// second caller can wait for the running execution to finish.
	Subscribe(ctx context.Context, channel string) (string, error)

	// Eval executes a Lua script atomically.
	//  • Claim script on exec:{repo}:{sha}:{pipeline}
	Eval(ctx context.Context, script string, keys []string, args ...any) (any, error)

	// Close connection
	Close() error
}
