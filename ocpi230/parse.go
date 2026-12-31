package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
)

// noSegments is the number of segments of the path of a list.
const noSegments = 0

// ParseSender reads a request to the Sender Interface, which is always a
// [GetList].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath. For the list it is empty or "/". The query is that of
// the URL.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path is not that of the list.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, Sender Interface.
func ParseSender(method, path string, query url.Values) (GetList, error) {
	if len(request.Segments(path)) != noSegments {
		return GetList{}, ocpi230http.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return GetList{}, ocpi230http.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if err != nil {
		return GetList{}, err
	}

	return NewGetList(page), nil
}

// ParseReceiver reads a request to the Receiver Interface: a [GetClientInfo] or
// a [PutClientInfo].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath, with or without a "/" in front. A GET request has no
// body, so its body is ignored.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path does not have two
//     segments.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET or PUT.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter and field that is wrong. A
// country_code or a party_id in the body that is not the same as in the URL is
// wrong. The case makes no difference.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, Receiver Interface.
//
//nolint:ireturn // The method decides the type.
func ParseReceiver(
	method, path string, body json.RawMessage,
) (Request, error) {
	segments := request.Segments(path)
	if len(segments) != request.OwnerSegments {
		return nil, ocpi230http.ErrUnknownRequest
	}

	switch method {
	case http.MethodGet:
		found, err := readGetClientInfo(segments)

		return resultOf(found, err)
	case http.MethodPut:
		found, err := readPutClientInfo(segments, body)

		return resultOf(found, err)
	default:
		return nil, ocpi230http.ErrMethodNotAllowed
	}
}

// resultOf returns found, or nil if there is an error.
//
//nolint:ireturn // ParseReceiver returns the interface.
func resultOf(found Request, err error) (Request, error) {
	if err != nil {
		return nil, err
	}

	return found, nil
}
