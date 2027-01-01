//go:build ignore

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/Tushar12222/opencache/api"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/google/uuid"
	"github.com/quic-go/quic-go"
)

type Client struct {
	destinationIP   string
	destinationPort int
}

func NewClient(ip string, port int) *Client {
	return &Client{
		destinationIP:   ip,
		destinationPort: port,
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

func TerminalRequestInput() *ocp.OCPRequest {
	var requestID string
	var command uint8
	var key string
	var valueType uint8
	var valueBytesString string
	var expiry int

	slog.Info("Enter requestID")
	_, err := fmt.Scan(&requestID)
	if err != nil {
		slog.Error("Input error", slog.String("requestID", err.Error()))
		os.Exit(1)
	}

	id, err := uuid.Parse(requestID)
	if err != nil {
		slog.Error("Input error", slog.String("requestID", err.Error()))
		os.Exit(1)
	}

	if id.Version() != 7 {
		slog.Error("Invalid input type", slog.String("requestID", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter command no")
	_, err = fmt.Scan(&command)
	if err != nil {
		slog.Error("Input error", slog.String("command", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter key")
	_, err = fmt.Scan(&key)
	if err != nil {
		slog.Error("Input error", slog.String("key", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter valueType")
	_, err = fmt.Scan(&valueType)
	if err != nil {
		slog.Error("Input error", slog.String("valueType", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter valueBytesString")
	_, err = fmt.Scan(&valueBytesString)
	if err != nil {
		slog.Error("Input error", slog.String("valueBytes", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter expiry")
	_, err = fmt.Scan(&expiry)
	if err != nil {
		slog.Error("Input error", slog.String("expiry", err.Error()))
		os.Exit(1)
	}

	valueBytes, err := base64.StdEncoding.DecodeString(valueBytesString)
	if err != nil {
		slog.Error("Parsing Error", slog.String("valueBytesString", err.Error()))
		os.Exit(1)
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

func TerminalDestinationServerInput() *Client {
	var destinationIP string
	var destinationPort int

	slog.Info("Enter destination IP")
	_, err := fmt.Scan(destinationIP)
	if err != nil {
		slog.Error("Input error", slog.String("destinationIP", err.Error()))
		os.Exit(1)
	}

	slog.Info("Enter destinationPort")
	_, err = fmt.Scan(destinationPort)
	if err != nil {
		slog.Error("Input error", slog.String("destinationPort", err.Error()))
		os.Exit(1)
	}

	return &Client{
		destinationIP:   destinationIP,
		destinationPort: destinationPort,
	}
}

func (client *Client) SendRequest(req *ocp.OCPRequest) (*ocp.OCPResponse, *ocp.OCPError) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	conn, err := quic.DialAddr(
		ctx,
		getServerAddress(client.destinationIP, int(client.destinationPort)),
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

	_, err = stream.Write(ocp.EncodeOCPRequest(req))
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

func main() {
	ocpRequest := TerminalRequestInput()
	ocpClient := TerminalDestinationServerInput()

	ocpResponse, err := ocpClient.SendRequest(ocpRequest)
	if err != nil {
		slog.Error("Error", slog.Uint64("ocpError", uint64(err.OcpErrorType)))
	}

	slog.Info("Received response", slog.Any("ocpResponse", *ocpResponse))
}
