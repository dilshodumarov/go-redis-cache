package gorediscache

import (
	"context"
	"encoding/json"
	"time"
)

// GetOrSetCache retrieves from cache or fetches and sets
func GetOrSetCache[T any](
	ctx context.Context,
	cache Cache,
	key string,
	fetchFunc func() (T, error),
) (T, error) {
	var zero T

	// Try get from Redis
	if cache.IsAvailable(ctx) {
		if cachedData, err := cache.Get(ctx, key); err == nil && len(cachedData) > 0 {
			var cached T
			if err := json.Unmarshal(cachedData, &cached); err == nil {
				return cached, nil
			}
		}
	}

	// Fetch from DB or another source
	data, err := fetchFunc()
	if err != nil {
		return zero, err
	}

	// Set to Redis
	if cache.IsAvailable(ctx) {
		if jsonBytes, err := json.Marshal(data); err == nil {
			_ = cache.Set(ctx, key, jsonBytes, 2*time.Minute)
		}
	}

	return data, nil
}
