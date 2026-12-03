package domain

import (
	"log/slog"
	"sync"
	"time"
)

type Value struct {
	valueType  byte
	valueBytes []byte
	expiration *time.Time
}

type Cache struct {
	kv    map[string]Value
	mutex sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		kv: make(map[string]Value),
	}
}

func (cache *Cache) removeKeyIfExpired(key string, val Value) bool {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	exp := val.expiration
	if exp == nil {
		return false
	}
	expirationTime := *exp
	now := time.Now().UTC()
	if expirationTime.Compare(now) <= 0 {
		delete(cache.kv, key)
	}
	return true
}

func (cache *Cache) RemoveExpiredKeys(cronLogger *slog.Logger) {
	for key, val := range cache.kv {
		cache.mutex.Lock()
		exp := val.expiration
		if exp == nil {
			cache.mutex.Unlock()
			continue
		}
		expirationTime := *exp
		now := time.Now().UTC()
		if expirationTime.Compare(now) <= 0 {
			cronLogger.Info("Deleting key", slog.String("key", key))
			delete(cache.kv, key)
		}
		cache.mutex.Unlock()
	}
}

func (cache *Cache) keyExists(key string, now time.Time) bool {
	cache.mutex.RLock()
	defer cache.mutex.RUnlock()
	val, exists := cache.kv[key]

	if exists {
		if val.expiration != nil {
			expirationTime := *val.expiration
			if expirationTime.Compare(now) <= 0 {
				return false
			}
		}
	}
	return exists
}

func (cache *Cache) getKey(key string, now time.Time) (byte, []byte, *time.Time, error) {
	cache.mutex.RLock()
	defer cache.mutex.RUnlock()
	val, exists := cache.kv[key]

	if !exists {
		return 0, nil, nil, &NotFoundError{Message: "key not found"}
	}

	if exists {
		if val.expiration != nil {
			expirationTime := *val.expiration
			if expirationTime.Compare(now) <= 0 {
				return 0, nil, nil, &NotFoundError{Message: "key not found"}
			}
		}
	}

	return val.valueType, val.valueBytes, val.expiration, nil
}

func (cache *Cache) putKey(key string, valueType byte, valueBytes []byte, now time.Time, expiration *time.Time) error {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	val, exists := cache.kv[key]

	if !exists {
		return &NotFoundError{Message: "key not found"}
	}

	if exists {
		if val.expiration != nil {
			expirationTime := *val.expiration
			if expirationTime.Compare(now) <= 0 {
				return &NotFoundError{Message: "key not found"}
			}
		}
	}

	if valueBytes != nil && expiration != nil {
		cache.kv[key] = Value{valueType, valueBytes, expiration}
	} else if valueBytes != nil {
		v := cache.kv[key]
		cache.kv[key] = Value{valueType: valueType, valueBytes: valueBytes, expiration: v.expiration}
	} else {
		v := cache.kv[key]
		cache.kv[key] = Value{valueType: v.valueType, valueBytes: v.valueBytes, expiration: nil}
	}
	return nil
}

func (cache *Cache) deleteKey(key string, now time.Time) error {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	val, exists := cache.kv[key]
	if !exists {
		return &NotFoundError{Message: "key not found"}
	}

	if exists {
		if val.expiration != nil {
			expirationTime := *val.expiration
			if expirationTime.Compare(now) <= 0 {
				return &NotFoundError{Message: "key not found"}
			}
		}
	}

	delete(cache.kv, key)
	return nil
}

func (cache *Cache) addKey(key string, valueType byte, valueBytes []byte, now time.Time, expiration *time.Time) error {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	val, exists := cache.kv[key]
	if exists {
		if val.expiration == nil {
			return &ConflictError{Message: "key already exists"}
		}
		expirationTime := *val.expiration
		if expirationTime.Compare(now) > 0 {
			return &ConflictError{Message: "key already exists"}
		}
	}

	cache.kv[key] = Value{valueType, valueBytes, expiration}
	return nil
}
