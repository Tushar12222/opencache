// Package ocpclient used to send requests to ocp over quic
package ocpclient

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"time"

	"github.com/quic-go/quic-go"
)

type Client struct {
	ip   string
	port uint
}

func NewClient(ip string, port uint) *Client {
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

func (client *Client) SendRequest() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	conn, err := quic.DialAddr(
		ctx,
		"192.168.1.100:4242",
		getTLSConfig(),
		nil,
	)
	if err != nil {
		panic(err)
	}
	defer conn.CloseWithError(0, "client finished")

	fmt.Println("Connected to QUIC server")

	stream, err := conn.OpenStreamSync(ctx)
	if err != nil {
		panic(err)
	}
	defer stream.Close()

	_, err = stream.Write([]byte("Hello from OCP client"))
	if err != nil {
		panic(err)
	}

	fmt.Println("Message sent")
}
