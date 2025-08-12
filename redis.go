package gorediscache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds Redis connection settings
type Config struct {
	Host     string
	Port     int
	DB       int
	Password string
}

// RedisDB is the Redis client wrapper
type RedisDB struct {
	Client *redis.Client
}

// New creates a new Redis connection
func New(cfg *Config) (*RedisDB, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisDB{Client: rdb}, nil
}

// Cache interface for different implementations
type Cache interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	Del(ctx context.Context, key string) error
	IsAvailable(ctx context.Context) bool
	GetCacheVersion(ctx context.Context, key string) int
	IncrementCacheVersion(ctx context.Context, key string)
}

// Set stores a value in Redis
func (c *RedisDB) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.Client.Set(ctx, key, value, expiration).Err()
}

// Get retrieves a value from Redis
func (c *RedisDB) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := c.Client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	return []byte(data), nil
}

// Del removes a key from Redis
func (c *RedisDB) Del(ctx context.Context, key string) error {
	return c.Client.Del(ctx, key).Err()
}

// IsAvailable checks Redis connection
func (c *RedisDB) IsAvailable(ctx context.Context) bool {
	return c.Client.Ping(ctx).Err() == nil
}

// GetCacheVersion returns the version number for a cache group
func (c *RedisDB) GetCacheVersion(ctx context.Context, key string) int {
	val, err := c.Client.Get(ctx, key).Result()
	if err != nil {
		return 0
	}
	v, err := strconv.Atoi(val)
	if err != nil {
		return 0
	}
	return v
}

// IncrementCacheVersion increases the version for a cache group
func (c *RedisDB) IncrementCacheVersion(ctx context.Context, key string) {
	current := c.GetCacheVersion(ctx, key)
	_ = c.Client.Set(ctx, key, strconv.Itoa(current+1), 0).Err()
}
