package api

import (
	"log/slog"
	"time"

	"github.com/Tushar12222/opencache/ocp"
	"github.com/Tushar12222/opencache/utils"
	"github.com/google/uuid"
	"github.com/quic-go/quic-go"
)

type Middleware func(*quic.Stream, *OCPHandler, *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError)

func extractRequestID(r *ocp.OCPRequest) string {
	requestID := r.RequestID
	return requestID
}

func validateRequestID(requestID string) *ocp.OCPError {
	_, err := uuid.Parse(requestID)
	if err != nil {
		return &ocp.OCPError{OcpErrorType: ocp.InvalidHeadersOCPError}
	}

	return nil
}

func LoggingMiddleware(stream *quic.Stream, handler OCPHandler, req *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	requestID := extractRequestID(req)
	command := req.Command
	start := time.Now()

	reqLogger := slog.Default().With(
		slog.String("request_id", requestID),
		slog.String("command", command.String()),
	)

	reqLogger.Info("stream request received")

	response, err := handler.handleOCPRequest(stream, req)

	reqLogger.Info("stream response completed",
		slog.Duration("latency", time.Since(start)),
	)

	return response, err
}

func RequestIDMiddleware(stream *quic.Stream, handler OCPHandler, req *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	requestID := extractRequestID(req)
	err := validateRequestID(requestID)
	if err != nil {
		return &ocp.OCPResponseBody{}, &ocp.OCPError{OcpErrorType: ocp.InvalidHeadersOCPError}
	}

	return handler.handleOCPRequest(stream, req)
}

func PanicRecoveryMiddleware(stream *quic.Stream, handler OCPHandler, req *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	defer func() {
		if err := recover(); err != nil {
			slog.Error("PANIC RECOVERED", slog.Any("error", err))
			utils.WriteOCPErrorResponse(stream, uint8(ocp.InternalServerOCPError))
		}
	}()
	return handler.handleOCPRequest(stream, req)
}

func RunMiddlwares(middlewares []Middleware, stream *quic.Stream, handler *OCPHandler, request *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	var response *ocp.OCPResponseBody
	var err *ocp.OCPError
	for _, middleware := range middlewares {
		response, err = middleware(stream, handler, request)
	}

	return response, err
}
