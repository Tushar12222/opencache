package utils

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/Tushar12222/opencache/domain"
	"github.com/Tushar12222/opencache/logging"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/google/uuid"
	"github.com/quic-go/quic-go"
)

type expectedRequestBody interface {
	PostKeyRequest | PatchKeyRequest
}

type ResponseBody interface {
	PostKeyResponse | PatchKeyResponse | GetKeyResponse | DeleteKeyResponse
}

func JSONDecoder[requestBody expectedRequestBody](body *io.ReadCloser) (*requestBody, error) {
	var dto requestBody
	decoder := json.NewDecoder(*body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dto); err != nil {
		return nil, err
	}

	return &dto, nil
}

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

func appendVersionToBuffer(buf *[]byte) {
	(*buf) = append((*buf), ocp.CurrentVersion)
}

func appendStatusToBuffer(buf *[]byte, status uint8) {
	(*buf) = append((*buf), status)
}

func appendErrorCodeToBuffer(buf *[]byte, errorCode uint8) {
	(*buf) = append((*buf), errorCode)
}

func appendResponseTypeToBuffer(buf *[]byte, responseType uint8) {
	(*buf) = append((*buf), responseType)
}

func WriteOCPErrorResponse(w *quic.Stream, errCode uint8) {
	errorBuffer := make([]byte, 3)
	appendVersionToBuffer(&errorBuffer)
	appendStatusToBuffer(&errorBuffer, 1)
	appendErrorCodeToBuffer(&errorBuffer, errCode)

	_, err := w.Write(errorBuffer)
	if err != nil {
		panic(err)
	}
}

func ParseErrorToOCPError(err error) *ocp.OCPError {
	if errors.Is(err, &domain.NotFoundError{}) {
		return &ocp.OCPError{OcpErrorType: ocp.KeyNotFoundOCPError}
	} else if errors.Is(err, &domain.BadRequestError{}) {
		return &ocp.OCPError{OcpErrorType: ocp.BadRequestOCPError}
	} else if errors.Is(err, &domain.ConflictError{}) {
		return &ocp.OCPError{OcpErrorType: ocp.DuplicateKeyOCPError}
	}

	return &ocp.OCPError{OcpErrorType: ocp.InternalServerOCPError}
}

// nil resBody = only acknowledge else send value
func WriteOCPResponse(w *quic.Stream, status int, resBody *OCPResponseBody) {
	var responseBuffer []byte

	if resBody == nil {
		responseBuffer = make([]byte, 3)
	} else {
		valueLen := len(resBody.ValueBytes)
		responseBuffer = make([]byte, 8+valueLen)
	}

	appendVersionToBuffer(&responseBuffer)
	appendStatusToBuffer(&responseBuffer, 0)

	if resBody == nil {
		appendResponseTypeToBuffer(&responseBuffer, 0)
	} else {
		appendResponseTypeToBuffer(&responseBuffer, 1)
	}

	err := json.NewEncoder(w).Encode(responseBuffer)
	if err != nil {
		panic(err)
	}
}

func JSONEncoder(data any) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	return jsonData, err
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

func removeDeadKeysThread(cache *domain.Cache, context context.Context) {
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
