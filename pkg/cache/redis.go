package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)


type Redis struct {
	client *redis.Client
}


func NewRedis(host, port, password string, db, maxRetries, poolSize int) (Interface, error) {
	client := redis.NewClient(&redis.Options{
		Addr:       fmt.Sprintf("%s:%s", host, port),
		Password:   password,
		DB:         db,
		MaxRetries: maxRetries,
		PoolSize:   poolSize,

		
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,

		
		PoolTimeout:     4 * time.Second,
		ConnMaxIdleTime: 5 * time.Minute,
	})

	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Redis{client: client}, nil
}


func (r *Redis) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	var data string

	switch v := value.(type) {
	case string:
		data = v
	case []byte:
		data = string(v)
	default:
		jsonData, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value: %w", err)
		}
		data = string(jsonData)
	}

	return r.client.Set(ctx, key, data, ttl).Err()
}


func (r *Redis) Get(ctx context.Context, key string) (string, error) {
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("key not found: %s", key)
		}
		return "", err
	}
	return result, nil
}


func (r *Redis) GetBytes(ctx context.Context, key string) ([]byte, error) {
	result, err := r.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return []byte(result), nil
}


func (r *Redis) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}


func (r *Redis) Exists(ctx context.Context, key string) (bool, error) {
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}


func (r *Redis) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	var data string

	switch v := value.(type) {
	case string:
		data = v
	case []byte:
		data = string(v)
	default:
		jsonData, err := json.Marshal(value)
		if err != nil {
			return false, fmt.Errorf("failed to marshal value: %w", err)
		}
		data = string(jsonData)
	}

	result, err := r.client.SetNX(ctx, key, data, ttl).Result()
	return result, err
}


func (r *Redis) Increment(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}


func (r *Redis) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return r.client.IncrBy(ctx, key, value).Result()
}


func (r *Redis) SetExpire(ctx context.Context, key string, ttl time.Duration) error {
	return r.client.Expire(ctx, key, ttl).Err()
}


func (r *Redis) GetTTL(ctx context.Context, key string) (time.Duration, error) {
	return r.client.TTL(ctx, key).Result()
}


func (r *Redis) DeleteByPattern(ctx context.Context, pattern string) error {
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		return nil
	}

	return r.client.Del(ctx, keys...).Err()
}


func (r *Redis) Pipeline() Pipeliner {
	return &RedisPipeline{pipe: r.client.Pipeline()}
}


func (r *Redis) Close() error {
	return r.client.Close()
}


func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}


type RedisPipeline struct {
	pipe redis.Pipeliner
}

func (rp *RedisPipeline) Set(key string, value interface{}, ttl time.Duration) StringCmd {
	var data string

	switch v := value.(type) {
	case string:
		data = v
	case []byte:
		data = string(v)
	default:
		jsonData, _ := json.Marshal(value)
		data = string(jsonData)
	}

	cmd := rp.pipe.Set(context.Background(), key, data, ttl)
	return &RedisStatusCmd{cmd: cmd}
}

func (rp *RedisPipeline) Get(key string) StringCmd {
	cmd := rp.pipe.Get(context.Background(), key)
	return &RedisStringCmd{cmd: cmd}
}

func (rp *RedisPipeline) Delete(keys ...string) IntCmd {
	cmd := rp.pipe.Del(context.Background(), keys...)
	return &RedisIntCmd{cmd: cmd}
}

func (rp *RedisPipeline) Exec(ctx context.Context) ([]Cmder, error) {
	cmds, err := rp.pipe.Exec(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]Cmder, len(cmds))
	for i, cmd := range cmds {
		result[i] = &RedisCmd{cmd: cmd}
	}

	return result, nil
}

func (rp *RedisPipeline) Discard() {
	rp.pipe.Discard()
}


type RedisCmd struct {
	cmd redis.Cmder
}

func (rc *RedisCmd) Err() error {
	return rc.cmd.Err()
}

type RedisStringCmd struct {
	cmd *redis.StringCmd
}

func (rsc *RedisStringCmd) Err() error {
	return rsc.cmd.Err()
}

func (rsc *RedisStringCmd) Val() string {
	return rsc.cmd.Val()
}

func (rsc *RedisStringCmd) Result() (string, error) {
	return rsc.cmd.Result()
}

type RedisIntCmd struct {
	cmd *redis.IntCmd
}

func (ric *RedisIntCmd) Err() error {
	return ric.cmd.Err()
}

func (ric *RedisIntCmd) Val() int64 {
	return ric.cmd.Val()
}

func (ric *RedisIntCmd) Result() (int64, error) {
	return ric.cmd.Result()
}

type RedisStatusCmd struct {
	cmd *redis.StatusCmd
}

func (rsc *RedisStatusCmd) Err() error {
	return rsc.cmd.Err()
}

func (rsc *RedisStatusCmd) Val() string {
	return rsc.cmd.Val()
}

func (rsc *RedisStatusCmd) Result() (string, error) {
	return rsc.cmd.Result()
}
