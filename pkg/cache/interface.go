package cache

import (
	"context"
	"time"
)


type Interface interface {
	
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	
	Get(ctx context.Context, key string) (string, error)

	
	GetBytes(ctx context.Context, key string) ([]byte, error)

	
	Delete(ctx context.Context, keys ...string) error

	
	Exists(ctx context.Context, key string) (bool, error)

	
	SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	
	Increment(ctx context.Context, key string) (int64, error)

	
	IncrementBy(ctx context.Context, key string, value int64) (int64, error)

	
	SetExpire(ctx context.Context, key string, ttl time.Duration) error

	
	GetTTL(ctx context.Context, key string) (time.Duration, error)

	
	DeleteByPattern(ctx context.Context, pattern string) error

	
	Pipeline() Pipeliner

	
	Close() error

	
	Ping(ctx context.Context) error
}


type Pipeliner interface {
	Set(key string, value interface{}, ttl time.Duration) StringCmd
	Get(key string) StringCmd
	Delete(keys ...string) IntCmd
	Exec(ctx context.Context) ([]Cmder, error)
	Discard()
}


type Cmder interface {
	Err() error
}

type StringCmd interface {
	Cmder
	Val() string
	Result() (string, error)
}

type IntCmd interface {
	Cmder
	Val() int64
	Result() (int64, error)
}
 