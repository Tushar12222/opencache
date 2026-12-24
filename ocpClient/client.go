// Package ocpclient used to send requests to ocp over quic
package ocpclient

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/Tushar12222/opencache/api"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/quic-go/quic-go"
)

type Client struct {
	ip   string
	port int
}

func NewClient(ip string, port int) *Client {
	return &Client{
		ip:   ip,
		port: port,
	}
}

func getTLSConfig() *tls.Config {
	certPEM, err := os.ReadFile("server.crt")
	if err != nil {
		panic(err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(certPEM) {
		panic("failed to add server certificate")
	}

	tlsConfig := &tls.Config{
		RootCAs:    roots,
		ServerName: "localhost",
		MinVersion: tls.VersionTLS13,
		NextProtos: []string{"ocp"},
	}

	return tlsConfig
}

func getServerAddress(ip string, port int) string {
	portNumber := strconv.Itoa(port)
	return fmt.Sprintf("%s:%s", ip, portNumber)
}

func (client *Client) SendRequest(req ocp.OCPRequest) (*ocp.OCPResponse, *ocp.OCPError) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	conn, err := quic.DialAddr(
		ctx,
		getServerAddress(client.ip, int(client.port)),
		getTLSConfig(),
		nil,
	)
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "client finished")

	slog.Info("Connected to QUIC server")

	stream, err := conn.OpenStreamSync(ctx)
	if err != nil {
		panic(err)
	}
	defer stream.Close()

	_, err = stream.Write(ocp.EncodeOCPRequest(&req))
	if err != nil {
		panic(err)
	}

	responseHeaderBytes := make([]byte, ocp.TotalResponseHeaderLengthBytes)

	_, err = io.ReadFull(stream, responseHeaderBytes)
	if err != nil {
		return &ocp.OCPResponse{}, &ocp.OCPError{OcpErrorType: ocp.InternalServerOCPError}
	}

	ocpResponseHeader, headerErr := ocp.ParseResponseHeaderBytes(responseHeaderBytes)
	if headerErr != nil {
		api.WriteOCPErrorResponse(stream, uint8(headerErr.OcpErrorType))
		return &ocp.OCPResponse{}, headerErr
	}

	responseBodyBytes := make([]byte, ocpResponseHeader.PayloadSize)
	ocpResponseBody, bodyErr := ocp.ParseResponseBodyBytes(responseBodyBytes)
	if bodyErr != nil {
		api.WriteOCPErrorResponse(stream, uint8(bodyErr.OcpErrorType))
		return &ocp.OCPResponse{}, bodyErr
	}

	ocpResponse := ocp.ConstructOCPResponse(ocpResponseHeader, ocpResponseBody)

	return ocpResponse, nil
}
