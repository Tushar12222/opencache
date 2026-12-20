package api

import (
	"encoding/json"

	"github.com/Tushar12222/opencache/ocp"
	"github.com/quic-go/quic-go"
)

func WriteOCPErrorResponse(w *quic.Stream, errCode uint8) {
	errorBuffer := make([]byte, 0, 5)
	ocp.AppendVersionToBuffer(&errorBuffer)
	ocp.AppendStatusToBuffer(&errorBuffer, 2)
	ocp.AppendPayloadSizeToBuffer(&errorBuffer)
	ocp.AppendErrorCodeToBuffer(&errorBuffer, errCode)

	_, err := w.Write(errorBuffer)
	if err != nil {
		panic(err)
	}
}

// nil resBody = only acknowledge else send value
func WriteOCPResponse(stream *quic.Stream, status int, resBody *ocp.OCPResponseBody) {
	var responseBuffer []byte

	if resBody == nil {
		responseBuffer = make([]byte, 0, 5)
	} else {
		valueLen := len(resBody.ValueBytes)
		responseBuffer = make([]byte, 0, 18+valueLen)
	}

	ocp.AppendVersionToBuffer(&responseBuffer)
	ocp.AppendStatusToBuffer(&responseBuffer, 0)

	if resBody == nil {
		ocp.AppendResponseTypeToBuffer(&responseBuffer, 0)
	} else {
		ocp.AppendResponseTypeToBuffer(&responseBuffer, 1)
	}

	ocp.AppendPayloadSizeToBuffer(&responseBuffer)

	err := json.NewEncoder(stream).Encode(responseBuffer)
	if err != nil {
		panic(err)
	}
}
