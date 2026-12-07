package api

import (
	"time"

	"github.com/Tushar12222/opencache/domain"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/Tushar12222/opencache/utils"
)

type Service struct {
	Cache *domain.Cache
}

func NewService(cache *domain.Cache) *Service {
	return &Service{
		Cache: cache,
	}
}

func (service *Service) keyExists(key string) bool {
	now := time.Now().UTC()
	return service.Cache.KeyExists(key, now)
}

func (service *Service) getKey(key string) (byte, []byte, *time.Time, *ocp.OCPError) {
	now := time.Now().UTC()
	valueType, valueBytes, expiry, err := service.Cache.GetKey(key, now)
	if err != nil {
		ocpError := utils.ParseErrorToOCPError(err)
		return 0, []byte{}, nil, ocpError
	}

	return valueType, valueBytes, expiry, nil
}

func (service *Service) addKey(key string, valueType byte, valueBytes []byte, exp int) *ocp.OCPError {
	var expiration *time.Time
	var now time.Time
	if exp != 0 {
		now = time.Now().UTC()
		expirationTime := now.Add(time.Duration(exp) * time.Millisecond)
		expiration = &expirationTime
	}

	if now.IsZero() {
		now = time.Now().UTC()
	}

	err := service.Cache.AddKey(key, valueType, valueBytes, now, expiration)
	if err != nil {
		ocpError := utils.ParseErrorToOCPError(err)
		return ocpError
	}

	return nil
}

func (service *Service) putKey(key string, valueType byte, valueBytes []byte, exp int) *ocp.OCPError {
	var expiration *time.Time
	var now time.Time
	if exp != 0 {
		now := time.Now().UTC()
		expirationTime := now.Add(time.Duration(exp) * time.Millisecond)
		expiration = &expirationTime
	}

	if now.IsZero() {
		now = time.Now().UTC()
	}

	err := service.Cache.PutKey(key, valueType, valueBytes, now, expiration)
	if err != nil {
		ocpError := utils.ParseErrorToOCPError(err)
		return ocpError
	}

	return nil
}

func (service *Service) deleteKey(key string) *ocp.OCPError {
	now := time.Now().UTC()

	err := service.Cache.DeleteKey(key, now)
	if err != nil {
		ocpError := utils.ParseErrorToOCPError(err)
		return ocpError
	}

	return nil
}
