package ocp

import (
	"encoding/binary"
	"errors"

	"github.com/Tushar12222/opencache/domain"
	"github.com/google/uuid"
)

const (
	VersionHeaderLengthBytes       int = 1
	PayloadSizeHeaderLengthBytes   int = 3
	CommandHeaderLengthBytes       int = 1
	StatusSizeHeaderLengthBytes    int = 1
	ResponseTypeLengthBytes        int = 1
	TotalRequestHeaderLengthBytes  int = VersionHeaderLengthBytes + PayloadSizeHeaderLengthBytes + CommandHeaderLengthBytes
	TotalResponseHeaderLengthBytes int = VersionHeaderLengthBytes + StatusSizeHeaderLengthBytes + ResponseTypeLengthBytes
	KeySizeHeaderLengthBytes       int = 3
	ValueSizeHeaderLengthBytes     int = 4
	ValueTypeHeaderLengthBytes     int = 1
	RequestIdBytesSize             int = 16
	ExpiryTimeBytesSize            int = 8
	StatusHeaderLengthBytes        int = 1
)

const (
	CurrentVersion      uint8  = 1
	MaxPayloadSizeBytes uint32 = 17 * 1024 * 1024
	MaxKeySizeBytes     uint32 = 64 * 1024
	MaxValueSizeBytes   uint32 = 16 * 1024 * 1024
)

//go:generate stringer -type=Command
type Command uint8

const (
	GetCommand Command = iota + 1
	PatchCommand
	PostCommand
	DeleteCommand
	ExistsCommand
)

type OCPRequestHeader struct {
	Version     uint8
	RequestId   string
	Command     Command
	PayloadSize uint16
}

type OCPRequestBody struct {
	KeyLength   uint32
	Key         string
	ValueLength uint32
	ValueType   byte
	Value       []byte
	Expiry      int
}

type OCPRequest struct {
	Version     uint8
	RequestID   string
	Command     Command
	PayloadSize uint16
	KeyLength   uint32
	Key         string
	ValueLength uint32
	ValueType   byte
	ValueBytes  []byte
	Expiry      int
}

type OCPResponseHeader struct {
	Version      uint8
	Status       uint8
	ResponseType uint8
	PayloadSize  uint16
}

type OCPResponse struct {
	Version      uint8
	Status       uint8
	ResponseType uint8
	PayloadSize  uint16
	ValueType    byte
	ValueLength  uint32
	ValueBytes   []byte
	Expiration   int64
}

type OCPResponseBody struct {
	ValueType   byte
	ValueLength uint32
	ValueBytes  []byte
	Expiration  int64
}

func ParseErrorToOCPError(err error) OCPError {
	if errors.Is(err, &domain.NotFoundError{}) {
		return OCPError{OcpErrorType: KeyNotFoundOCPError}
	} else if errors.Is(err, &domain.BadRequestError{}) {
		return OCPError{OcpErrorType: BadRequestOCPError}
	} else if errors.Is(err, &domain.ConflictError{}) {
		return OCPError{OcpErrorType: DuplicateKeyOCPError}
	}

	return OCPError{OcpErrorType: InternalServerOCPError}
}

func ToOCPResponseBody(valueType byte, valueLength uint32, valueBytes []byte, expiration int64) (*OCPResponseBody, *OCPError) {
	l := uint32(len(valueBytes))

	if l > valueLength {
		return &OCPResponseBody{}, &OCPError{OcpErrorType: InternalServerOCPError}
	}

	return &OCPResponseBody{
		valueType,
		valueLength,
		valueBytes,
		expiration,
	}, nil
}

type OCPError struct {
	OcpErrorType OCPErrorType
}

type OCPErrorType uint8

const (
	KeyNotFoundOCPError OCPErrorType = iota + 1
	DuplicateKeyOCPError
	BadRequestOCPError
	InternalServerOCPError
	InvalidHeadersOCPError
	InvalidPayloadOCPError
)

func ConstructOCPRequest(ocpRequestHeader *OCPRequestHeader, ocpRequestBody *OCPRequestBody) *OCPRequest {
	return &OCPRequest{
		Version:     ocpRequestHeader.Version,
		Command:     ocpRequestHeader.Command,
		PayloadSize: ocpRequestHeader.PayloadSize,
		KeyLength:   ocpRequestBody.KeyLength,
		Key:         ocpRequestBody.Key,
		ValueLength: ocpRequestBody.ValueLength,
		ValueType:   ocpRequestBody.ValueType,
		ValueBytes:  ocpRequestBody.Value,
		Expiry:      ocpRequestBody.Expiry,
	}
}

func ConstructOCPResponse(ocpResponseHeader *OCPResponseHeader, ocpResponseBody *OCPResponseBody) *OCPResponse {
	return &OCPResponse{
		Version:      ocpResponseHeader.Version,
		Status:       ocpResponseHeader.Status,
		ResponseType: ocpResponseHeader.ResponseType,
		PayloadSize:  ocpResponseHeader.PayloadSize,
		ValueType:    ocpResponseBody.ValueType,
		ValueLength:  ocpResponseBody.ValueLength,
		ValueBytes:   ocpResponseBody.ValueBytes,
		Expiration:   ocpResponseBody.Expiration,
	}
}

func AppendVersionToBuffer(buf *[]byte) {
	(*buf) = append((*buf), CurrentVersion)
}

func AppendStatusToBuffer(buf *[]byte, status uint8) {
	(*buf) = append((*buf), status)
}

func AppendErrorCodeToBuffer(buf *[]byte, errorCode uint8) {
	(*buf) = append((*buf), errorCode)
}

func AppendResponseTypeToBuffer(buf *[]byte, responseType uint8) {
	(*buf) = append((*buf), responseType)
}

func AppendRequestIDToBuffer(buf *[]byte, requestID string) {
	(*buf) = append((*buf), requestID...)
}

func AppendCommandToBuffer(buf *[]byte, command uint8) {
	(*buf) = append((*buf), command)
}

func AppendPayloadSizeToBuffer(buf *[]byte, payloadSize uint16) {
	var temp [4]byte
	binary.BigEndian.PutUint32(temp[:], uint32(payloadSize))
	(*buf) = append((*buf), temp[1:]...)
}

func AppendKeyLengthToBuffer(buf *[]byte, keylength uint32) {
	var temp [4]byte
	binary.BigEndian.PutUint32(temp[:], keylength)
	(*buf) = append((*buf), temp[1:]...)
}

func AppendKeyToBuffer(buf *[]byte, key string) {
	(*buf) = append((*buf), key...)
}

func AppendValueLengthToBuffer(buf *[]byte, valueLength uint32) {
	var temp [4]byte
	binary.BigEndian.PutUint32(temp[:], valueLength)
	(*buf) = append((*buf), temp[:]...)
}

func AppendValueTypeToBuffer(buf *[]byte, valueType uint8) {
	(*buf) = append((*buf), valueType)
}

func AppendValueBytesToBuffer(buf *[]byte, valueBytes []byte) {
	(*buf) = append((*buf), valueBytes...)
}

func AppendExpiryToBuffer(buf *[]byte, expiry int) {
	var temp [8]byte
	binary.BigEndian.PutUint64(temp[:], uint64(expiry))

	(*buf) = append((*buf), temp[:]...)
}

func ParseResponseHeaderBytes(data []byte) (*OCPResponseHeader, *OCPError) {
	index := 0

	versionBytes := data[index : index+VersionHeaderLengthBytes]
	versionByte := versionBytes[0]
	index = index + VersionHeaderLengthBytes

	statusBytes := data[index : index+StatusHeaderLengthBytes]
	statusByte := statusBytes[0]
	index = index + StatusHeaderLengthBytes

	responseTypeBytes := data[index : index+ResponseTypeLengthBytes]
	responseTypeByte := responseTypeBytes[0]
	index = index + ResponseTypeLengthBytes

	payloadSizeBytes := data[index : index+PayloadSizeHeaderLengthBytes]
	payloadSize := binary.BigEndian.Uint32(payloadSizeBytes)

	return &OCPResponseHeader{
		Version:      versionByte,
		Status:       statusByte,
		ResponseType: responseTypeByte,
		PayloadSize:  uint16(payloadSize),
	}, nil
}

func ParseResponseBodyBytes(data []byte) (*OCPResponseBody, *OCPError) {
	index := 0

	valueLengthBytes := data[index : index+ValueSizeHeaderLengthBytes]
	valueSize := binary.BigEndian.Uint32(valueLengthBytes)
	if valueSize > MaxValueSizeBytes {
		return &OCPResponseBody{}, &OCPError{OcpErrorType: InvalidPayloadOCPError}
	}

	index += ValueSizeHeaderLengthBytes

	valueTypeBytes := data[index : index+ValueTypeHeaderLengthBytes]
	index += ValueTypeHeaderLengthBytes
	valueTypeByte := valueTypeBytes[0]

	valueBytes := data[index : index+int(valueSize)]

	expiryTimeBytes := data[index : index+ExpiryTimeBytesSize]
	expiryTime := binary.BigEndian.Uint64(expiryTimeBytes)
	return &OCPResponseBody{
		ValueType:   valueTypeByte,
		ValueLength: valueSize,
		ValueBytes:  valueBytes,
		Expiration:  int64(expiryTime),
	}, nil
}

func ParseRequestHeaderBytes(data []byte) (*OCPRequestHeader, *OCPError) {
	index := 0

	versionBytes := data[index : index+VersionHeaderLengthBytes]
	versionByte := versionBytes[0]
	index = index + VersionHeaderLengthBytes

	requestIdBytes := data[index : index+RequestIdBytesSize]
	index = index + RequestIdBytesSize
	requestId, err := uuid.FromBytes(requestIdBytes)
	if err != nil {
		return &OCPRequestHeader{}, &OCPError{OcpErrorType: InvalidHeadersOCPError}
	}
	parsedRequestId := requestId.String()

	commandBytes := data[index : index+CommandHeaderLengthBytes]
	commandByte := commandBytes[0]
	index = index + CommandHeaderLengthBytes

	payloadBytes := data[index : index+PayloadSizeHeaderLengthBytes]

	version := uint8(versionByte)
	if version != CurrentVersion {
		return &OCPRequestHeader{}, &OCPError{OcpErrorType: InvalidHeadersOCPError}
	}

	parsedCommand := int8(commandByte)
	if parsedCommand < 1 || parsedCommand > 5 {
		return &OCPRequestHeader{}, &OCPError{OcpErrorType: InvalidHeadersOCPError}
	}
	command := Command(parsedCommand)

	payloadSize := binary.BigEndian.Uint16(payloadBytes)
	if uint32(payloadSize) > MaxPayloadSizeBytes {
		return &OCPRequestHeader{}, &OCPError{OcpErrorType: InvalidHeadersOCPError}
	}

	return &OCPRequestHeader{
		Version:     version,
		RequestId:   parsedRequestId,
		Command:     command,
		PayloadSize: payloadSize,
	}, nil
}

func ParseRequestPayloadBytes(data []byte) (*OCPRequestBody, *OCPError) {
	index := 0
	keyLengthBytes := data[index : index+KeySizeHeaderLengthBytes]
	keySize := uint32(binary.BigEndian.Uint16(keyLengthBytes))

	if keySize > MaxKeySizeBytes {
		return &OCPRequestBody{}, &OCPError{OcpErrorType: InvalidPayloadOCPError}
	}
	index += KeySizeHeaderLengthBytes

	keyBytes := data[index : index+int(keySize)]
	key := string(keyBytes)

	valueLengthBytes := data[index : index+ValueSizeHeaderLengthBytes]
	valueSize := binary.BigEndian.Uint32(valueLengthBytes)
	if valueSize > MaxValueSizeBytes {
		return &OCPRequestBody{}, &OCPError{OcpErrorType: InvalidPayloadOCPError}
	}

	index += ValueSizeHeaderLengthBytes

	valueTypeBytes := data[index : index+ValueTypeHeaderLengthBytes]
	index += ValueTypeHeaderLengthBytes
	valueTypeByte := valueTypeBytes[0]

	valueBytes := data[index : index+int(valueSize)]

	expiryTimeBytes := data[index : index+ExpiryTimeBytesSize]
	expiryTime := binary.BigEndian.Uint64(expiryTimeBytes)

	return &OCPRequestBody{
		KeyLength:   keySize,
		Key:         key,
		ValueLength: valueSize,
		ValueType:   valueTypeByte,
		Value:       valueBytes,
		Expiry:      int(expiryTime),
	}, nil
}

func EncodeOCPRequest(req *OCPRequest) []byte {
	buf := make([]byte, 37+len(req.Key), len(req.ValueBytes))
	AppendVersionToBuffer(&buf)
	AppendRequestIDToBuffer(&buf, req.RequestID)
	AppendCommandToBuffer(&buf, uint8(req.Command))
	AppendPayloadSizeToBuffer(&buf, req.PayloadSize)
	AppendKeyLengthToBuffer(&buf, req.KeyLength)
	AppendKeyToBuffer(&buf, req.Key)
	AppendValueLengthToBuffer(&buf, req.ValueLength)
	AppendValueTypeToBuffer(&buf, req.ValueType)
	AppendValueBytesToBuffer(&buf, req.ValueBytes)
	AppendExpiryToBuffer(&buf, req.Expiry)

	return buf
}
