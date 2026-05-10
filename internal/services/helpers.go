package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"backend/internal/cache"
)

func makeListCacheKey(prefix string, value any) string {
	raw, _ := json.Marshal(value)
	return fmt.Sprintf("%s:%s", prefix, raw)
}

func cacheGet[T any](store cache.Store, key string) (*T, bool, error) {
	if store == nil {
		return nil, false, nil
	}

	var payload T
	ok, err := store.Get(context.Background(), key, &payload)
	if err != nil || !ok {
		return nil, ok, err
	}

	return &payload, true, nil
}

func cacheSet(store cache.Store, key string, value any) {
	if store == nil {
		return
	}
	_ = store.Set(context.Background(), key, value, 2*time.Minute)
}

func cacheInvalidate(store cache.Store, prefix string) {
	if store == nil {
		return
	}
	_ = store.DeletePattern(context.Background(), prefix+"*")
}
