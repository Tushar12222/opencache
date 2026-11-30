// Package ocpclient used to send requests to ocp over quic
package ocpclient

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

func SendRequest() {
}
