package utils

import (
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"time"

	"github.com/Tushar12222/opencache/domain"
	"github.com/Tushar12222/opencache/logging"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/google/uuid"
)

func FormatError(err any) error {
	var e error
	switch concreteErr := err.(type) {
	case *domain.NotFoundError:
		e = concreteErr

	case *domain.ConflictError:
		e = concreteErr

	case *domain.BadRequestError:
		e = concreteErr

	case *domain.InternalServerError:
		concreteErr.Message = "something went wrong"

	default:
		e = &domain.InternalServerError{Message: "something went wrong"}
	}
	return e
}

func GenerateJobID(
	generate func() (uuid.UUID, error),
) string {
	uuid, err := generate()
	if err != nil {
		panic(err)
	}

	return uuid.String()
}

func RemoveDeadKeysThread(cache *domain.Cache, context context.Context) {
	backgroundThreadInterval := 10 * time.Second
	ticker := time.NewTicker(backgroundThreadInterval)
	defer ticker.Stop()
	for {
		select {
		case <-context.Done():
			slog.Info("Stopping cron")
			return
		case <-ticker.C:
			jobID := GenerateJobID(uuid.NewV7)
			cronLogger := logging.NewCronLogger("remove-expired-keys", jobID)
			cronLogger.Info("Starting cron")
			for key, val := range cache.KV {
				deleted := cache.RemoveKeyIfExpired(key, val)
				if deleted {
					cronLogger.Info("Deleting key", slog.String("key", key))
				}
			}

		}
	}
}

func TerminalRequestInput() *ocp.OCPRequest {
	var requestID string
	var command uint8
	var key string
	var valueType uint8
	var valueBytesString string
	var expiry int

	_, err := fmt.Scan(requestID)
	if err != nil {
		slog.Error("Input error", slog.String("requestID", err.Error()))
		return nil
	}
	_, err = fmt.Scan(command)
	if err != nil {
		slog.Error("Input error", slog.String("command", err.Error()))
		return nil
	}
	_, err = fmt.Scan(key)
	if err != nil {
		slog.Error("Input error", slog.String("key", err.Error()))
		return nil
	}
	_, err = fmt.Scan(valueType)
	if err != nil {
		slog.Error("Input error", slog.String("valueType", err.Error()))
		return nil
	}
	_, err = fmt.Scan(valueBytesString)
	if err != nil {
		slog.Error("Input error", slog.String("valueBytes", err.Error()))
		return nil
	}
	_, err = fmt.Scan(expiry)
	if err != nil {
		slog.Error("Input error", slog.String("expiry", err.Error()))
		return nil
	}

	valueBytes, err := base64.StdEncoding.DecodeString(valueBytesString)
	if err != nil {
		slog.Error("Parsing Error", slog.String("valueBytesString", err.Error()))
		return nil
	}

	return &ocp.OCPRequest{
		Version:     ocp.CurrentVersion,
		RequestID:   requestID,
		Command:     ocp.Command(command),
		PayloadSize: 22,
		KeyLength:   22,
		Key:         key,
		ValueLength: 22,
		ValueType:   valueType,
		ValueBytes:  []byte(valueBytes),
		Expiry:      expiry,
	}
}
