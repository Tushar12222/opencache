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

func (handler *OCPHandler) handleOCPKeyExists(w *quic.Stream, r *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := domain.KeyExistsRequest{Key: key}
	if err := request.Validate(); err != nil {
		ocpErr := ocp.ParseErrorToOCPError(err)
		return &ocp.OCPResponseBody{}, &ocpErr
	}
	exists := handler.Service.keyExists(key)

	var valueBytes []byte

	if exists {
		valueBytes = []byte{0x01}
	} else {
		valueBytes = []byte{0x00}
	}

	existsResponseBody, err := ocp.ToOCPResponseBody(1, 1, valueBytes, 0)
	if err != nil {
		return &ocp.OCPResponseBody{}, err
	}

	return existsResponseBody, nil
}

func (handler *OCPHandler) handleOCPGetKey(w *quic.Stream, r *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := domain.GetKeyRequest{Key: key}
	if err := request.Validate(); err != nil {
		ocpErr := ocp.ParseErrorToOCPError(err)
		return &ocp.OCPResponseBody{}, &ocpErr
	}
	valueType, valueBytes, expiration, err := handler.Service.getKey(key)
	if err != nil {
		return &ocp.OCPResponseBody{}, err
	}

	if expiration == nil {
		getResponseBody, err := ocp.ToOCPResponseBody(valueType, uint32(len(valueBytes)), valueBytes, 0)
		if err != nil {
			return &ocp.OCPResponseBody{}, err
		}

		return getResponseBody, nil
	}

	getResponseBody, error := ocp.ToOCPResponseBody(valueType, uint32(len(valueBytes)), valueBytes, expiration.Unix())
	if error != nil {
		return &ocp.OCPResponseBody{}, err
	}

	return getResponseBody, nil
}

func (handler *OCPHandler) handleOCPPostKey(w *quic.Stream, r *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	key := r.Key

	postRequest := domain.PostKeyRequest{
		Key:        r.Key,
		ValueType:  r.ValueType,
		ValueBytes: r.ValueBytes,
		Expiry:     r.Expiry,
	}

	if err := postRequest.Validate(); err != nil {
		ocpErr := ocp.ParseErrorToOCPError(err)
		return &ocp.OCPResponseBody{}, &ocpErr
	}

	err := handler.Service.addKey(key, postRequest.ValueType, postRequest.ValueBytes, postRequest.Expiry)
	if err != nil {
		return &ocp.OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPPatchKey(w *quic.Stream, r *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	key := r.Key

	patchRequest := domain.PatchKeyRequest{
		Key:        r.Key,
		ValueType:  r.ValueType,
		ValueBytes: r.ValueBytes,
		Expiry:     r.Expiry,
	}

	if err := patchRequest.Validate(); err != nil {
		ocpErr := ocp.ParseErrorToOCPError(err)
		return &ocp.OCPResponseBody{}, &ocpErr
	}

	err := handler.Service.putKey(key, patchRequest.ValueType, patchRequest.ValueBytes, patchRequest.Expiry)
	if err != nil {
		return &ocp.OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPDeleteKey(w *quic.Stream, r *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	key := r.Key
	request := domain.DeleteKeyRequest{Key: key}
	if err := request.Validate(); err != nil {
		ocpErr := ocp.ParseErrorToOCPError(err)
		return &ocp.OCPResponseBody{}, &ocpErr
	}
	err := handler.Service.deleteKey(key)
	if err != nil {
		return &ocp.OCPResponseBody{}, err
	}

	return nil, nil
}

func (handler *OCPHandler) handleOCPRequest(w *quic.Stream, request *ocp.OCPRequest) (*ocp.OCPResponseBody, *ocp.OCPError) {
	var responseBody *ocp.OCPResponseBody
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
