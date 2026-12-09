// Package domain holds all domain functions and entities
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
	KV    map[string]Value
	Mutex sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		KV: make(map[string]Value),
	}
}

func (cache *Cache) RemoveKeyIfExpired(key string, val Value) bool {
	cache.Mutex.Lock()
	defer cache.Mutex.Unlock()
	exp := val.expiration
	if exp == nil {
		return false
	}
	expirationTime := *exp
	now := time.Now().UTC()
	if expirationTime.Compare(now) <= 0 {
		delete(cache.KV, key)
	}
	return true
}

func (cache *Cache) RemoveExpiredKeys(cronLogger *slog.Logger) {
	for key, val := range cache.KV {
		cache.Mutex.Lock()
		exp := val.expiration
		if exp == nil {
			cache.Mutex.Unlock()
			continue
		}
		expirationTime := *exp
		now := time.Now().UTC()
		if expirationTime.Compare(now) <= 0 {
			cronLogger.Info("Deleting key", slog.String("key", key))
			delete(cache.KV, key)
		}
		cache.Mutex.Unlock()
	}
}

func (cache *Cache) KeyExists(key string, now time.Time) bool {
	cache.Mutex.RLock()
	defer cache.Mutex.RUnlock()
	val, exists := cache.KV[key]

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

func (cache *Cache) GetKey(key string, now time.Time) (byte, []byte, *time.Time, error) {
	cache.Mutex.RLock()
	defer cache.Mutex.RUnlock()
	val, exists := cache.KV[key]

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

func (cache *Cache) PutKey(key string, valueType byte, valueBytes []byte, now time.Time, expiration *time.Time) error {
	cache.Mutex.Lock()
	defer cache.Mutex.Unlock()
	val, exists := cache.KV[key]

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
		cache.KV[key] = Value{valueType, valueBytes, expiration}
	} else if valueBytes != nil {
		v := cache.KV[key]
		cache.KV[key] = Value{valueType: valueType, valueBytes: valueBytes, expiration: v.expiration}
	} else {
		v := cache.KV[key]
		cache.KV[key] = Value{valueType: v.valueType, valueBytes: v.valueBytes, expiration: nil}
	}
	return nil
}

func (cache *Cache) DeleteKey(key string, now time.Time) error {
	cache.Mutex.Lock()
	defer cache.Mutex.Unlock()
	val, exists := cache.KV[key]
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

	delete(cache.KV, key)
	return nil
}

func (cache *Cache) AddKey(key string, valueType byte, valueBytes []byte, now time.Time, expiration *time.Time) error {
	cache.Mutex.Lock()
	defer cache.Mutex.Unlock()
	val, exists := cache.KV[key]
	if exists {
		if val.expiration == nil {
			return &ConflictError{Message: "key already exists"}
		}
		expirationTime := *val.expiration
		if expirationTime.Compare(now) > 0 {
			return &ConflictError{Message: "key already exists"}
		}
	}

	cache.KV[key] = Value{valueType, valueBytes, expiration}
	return nil
}
