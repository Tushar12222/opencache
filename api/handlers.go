package api

import (
	"github.com/Tushar12222/opencache/domain"
	"github.com/Tushar12222/opencache/ocp"
	"github.com/quic-go/quic-go"
)

type OCPHandler struct {
	Service *Service
}

func NewOCPHandler() *OCPHandler {
	cache := domain.NewCache()
	service := NewService(cache)
	return &OCPHandler{
		Service: service,
	}
}

func (handler *OCPHandler) handleOCPKeyExists(w *quic.Stream, r *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := KeyExistsRequest{Key: key}
	if err := request.Validate(); err != nil {
		return &OCPResponseBody{}, err
	}
	exists := handler.Service.keyExists(key)

	var valueBytes []byte

	if exists {
		valueBytes = []byte{0x01}
	} else {
		valueBytes = []byte{0x00}
	}

	existsResponseBody, err := toOCPResponseBody(1, 1, valueBytes, nil)
	if err != nil {
		return &OCPResponseBody{}, err
	}

	return existsResponseBody, nil
}

func (handler *OCPHandler) handleOCPGetKey(w *quic.Stream, r *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := GetKeyRequest{Key: key}
	if err := request.Validate(); err != nil {
		return &OCPResponseBody{}, err
	}
	valueType, valueBytes, expiration, err := handler.Service.getKey(key)
	if err != nil {
		return &OCPResponseBody{}, err
	}

	if expiration == nil {
		getResponseBody, err := toOCPResponseBody(valueType, uint32(len(valueBytes)), valueBytes, nil)
		if err != nil {
			return &OCPResponseBody{}, err
		}

		return getResponseBody, nil
	}

	getResponseBody, error := toOCPResponseBody(valueType, uint32(len(valueBytes)), valueBytes, expiration)
	if error != nil {
		return &OCPResponseBody{}, err
	}

	return getResponseBody, nil
}

func (handler *OCPHandler) handleOCPPostKey(w *quic.Stream, r *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	key := r.Key

	postRequest := PostKeyRequest{
		r.Key,
		r.ValueType,
		r.ValueBytes,
		r.Expiry,
	}

	if err := postRequest.Validate(); err != nil {
		return &OCPResponseBody{}, err
	}

	err := handler.Service.addKey(key, postRequest.ValueType, postRequest.ValueBytes, postRequest.Expiry)
	if err != nil {
		return &OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPPatchKey(w *quic.Stream, r *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	key := r.Key

	patchRequest := PatchKeyRequest{
		Key:        r.Key,
		ValueType:  r.ValueType,
		ValueBytes: r.ValueBytes,
		Expiry:     r.Expiry,
	}

	if err := patchRequest.Validate(); err != nil {
		return &OCPResponseBody{}, err
	}

	err := handler.Service.putKey(key, patchRequest.ValueType, patchRequest.ValueBytes, patchRequest.Expiry)
	if err != nil {
		return &OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPDeleteKey(w *quic.Stream, r *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := DeleteKeyRequest{Key: key}
	if err := request.Validate(); err != nil {
		return &OCPResponseBody{}, err
	}
	err := handler.Service.deleteKey(key)
	if err != nil {
		return &OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPRequest(w *quic.Stream, request *ocp.OCPRequest) (*OCPResponseBody, *ocp.OCPError) {
	var responseBody *OCPResponseBody
	var err *ocp.OCPError

	switch request.Command {
	case ocp.PatchCommand:
		responseBody, err = handler.handleOCPPatchKey(w, request)
	case ocp.GetCommand:
		responseBody, err = handler.handleOCPGetKey(w, request)
	case ocp.PostCommand:
		responseBody, err = handler.handleOCPPostKey(w, request)
	case ocp.DeleteCommand:
		responseBody, err = handler.handleOCPDeleteKey(w, request)
	case ocp.ExistsCommand:
		responseBody, err = handler.handleOCPKeyExists(w, request)
	}

	return responseBody, err
}
