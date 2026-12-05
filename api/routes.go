package api

import (
	"github.com/Tushar12222/opencache/ocp"
	"github.com/quic-go/quic-go"
)

type (
	OCPHandlerFunc func(w *quic.Stream, r *ocp.OCPRequest)
)

type OCPRoute struct {
	Command string
	Handler OCPHandlerFunc
}
