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
	ocp.AppendPayloadSizeToBuffer(&errorBuffer, 1)
	ocp.AppendErrorCodeToBuffer(&errorBuffer, errCode)

	_, err := w.Write(errorBuffer)
	if err != nil {
		panic(err)
	}
}

func calculateResponseBodySize(resBody *ocp.OCPResponseBody) uint16 {
	totalSize := 0
	totalSize += 1
	totalSize += 4
	totalSize += len(resBody.ValueBytes)

	if resBody.Expiration != nil {
		totalSize += 8
	}

	return uint16(totalSize)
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

	ocp.AppendPayloadSizeToBuffer(&responseBuffer, calculateResponseBodySize(resBody))
	ocp.AppendValueTypeToBuffer(&responseBuffer, resBody.ValueType)
	ocp.AppendValueLengthToBuffer(&responseBuffer, resBody.ValueLength)
	ocp.AppendValueBytesToBuffer(&responseBuffer, resBody.ValueBytes)
	ocp.AppendExpiryToBuffer(&responseBuffer, int(resBody.Expiration.Unix()))

	err := json.NewEncoder(stream).Encode(responseBuffer)
	if err != nil {
		panic(err)
	}
}
