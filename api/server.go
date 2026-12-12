package api

import (
	"context"
	"crypto/tls"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tushar12222/opencache/domain"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/Tushar12222/opencache/utils"
	"github.com/quic-go/quic-go"
)

var (
	ServerPort   = 8080
	ReadTimeout  = 5 * time.Second
	WriteTimeout = 10 * time.Second
	IdleTimeout  = 120 * time.Second
)

var globalContext context.Context

func InitializeGlobalContext() context.CancelFunc {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	globalContext = ctx
	return stop
}

func GetGlobalContext() context.Context {
	return globalContext
}

func shutDownQuicListener(listener *quic.Listener, ctx context.Context) {
	if err := listener.Close(); err != nil {
		slog.Error("Quic listener shutdown", "error", err)
	}
}

func CleanUp(listener *quic.Listener) context.CancelFunc {
	slog.Info("Cleaning up resources")
	cleanUpTimeout := 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), cleanUpTimeout)
	shutDownQuicListener(listener, ctx)
	return cancel
}

func ListenForInterrupt(serverErr chan error) {
	select {
	case <-GetGlobalContext().Done():
		slog.Info("Interrupt received")

	case err := <-serverErr:
		if err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}
}

func StartCronJob(cache *domain.Cache, context context.Context, removeExpiredKeyCron func(*domain.Cache, context.Context)) {
	go removeExpiredKeyCron(cache, context)
}

func ListenAndServe(listener *quic.Listener, handler *OCPHandler, middlewares []Middleware) error {
	for {
		conn, err := listener.Accept(context.Background())
		if err != nil {
			return err
		}

		go handleConnection(conn, handler, middlewares)
	}
}

func handleConnection(conn *quic.Conn, handler *OCPHandler, middlewares []Middleware) {
	for {
		stream, err := conn.AcceptStream(context.Background())
		if err != nil {
			if conn.Context().Err() != nil {
				cause := context.Cause(conn.Context())
				closeErr := conn.CloseWithError(1, cause.Error())

				if closeErr != nil {
					slog.Error("Failed to close QUIC connection",
						"close_error", closeErr.Error(),
					)
					return
				}

				slog.Error("QUIC connection closed",
					"accept_error", err,
					"connection_cause", cause,
				)
				return
			}

			slog.Error("Failed to accept stream", "error", err.Error())
			continue
		}

		go handleStream(stream, handler, middlewares)
	}
}

func handleStream(stream *quic.Stream, handler *OCPHandler, middlewares []Middleware) {
	headerBuffer := make([]byte, ocp.TotalHeaderLengthBytes)

	_, err := io.ReadFull(stream, headerBuffer)
	if err != nil {
		// Handle incomplete header or stream error
		return
	}
	parsedRequestHeaders, headerErr := ocp.ParseHeaderBytes(headerBuffer)
	if headerErr != nil {
		utils.WriteOCPErrorResponse(stream, uint8(headerErr.OcpErrorType))
		return
	}

	payloadBuffer := make([]byte, parsedRequestHeaders.PayloadSize)
	_, err = io.ReadFull(stream, payloadBuffer)
	if err != nil {
		return
	}

	parsedRequestPayload, payloadErr := ocp.ParsePayloadBytes(payloadBuffer)
	if err != nil {
		utils.WriteOCPErrorResponse(stream, uint8(payloadErr.OcpErrorType))
		return
	}

	request := ocp.ConstructOCPRequest(parsedRequestHeaders, parsedRequestPayload)

	ocpResponse, ocpErr := RunMiddlwares(middlewares, stream, handler, request)
	if ocpErr != nil {
		utils.WriteOCPErrorResponse(stream, uint8(ocpErr.OcpErrorType))
		return
	}

	utils.WriteOCPResponse(stream, 0, ocpResponse)

	err = stream.Close()
	if err != nil {
		slog.Error("Failed to close stream", "error", err.Error())
	}
}

func loadCertificate(certFile string, keyFile string) (tls.Certificate, error) {
	return tls.LoadX509KeyPair(certFile, keyFile)
}

const (
	certFilePath = "server.crt"
	keyFilePath  = "server.key"
)

func InitializeQuicListener(port string, config *quic.Config) *quic.Listener {
	certificate, error := loadCertificate(certFilePath, keyFilePath)
	if error != nil {
		panic(error)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{
			certificate,
		},
		MinVersion: tls.VersionTLS13,
		NextProtos: []string{"opc"},
	}

	listener, err := quic.ListenAddr(
		port,
		tlsConfig,
		config,
	)
	if err != nil {
		slog.Error("Quic listener failed to start", "error", err.Error())
		panic(err)
	}

	return listener
}
