package ocpi230

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const putSection = "Hub Client Info, Receiver Interface, PUT Method"

// PutClientInfo is the request of a Hub to push a new or updated ClientInfo
// object to a connected party, on the Receiver Interface.
//
// The table of the spec calls the parameters the country code and the party ID
// "of the eMSP sending this PUT request to the CPO system", but the Hub sends
// it. Here they are those of the ClientInfo object, as in the example of the
// spec and in its GET.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, Receiver Interface, PUT Method.
type PutClientInfo struct {
	target

	object ocpi230http.Decoded[types.ClientInfo]
	body   json.RawMessage
}

// NewPutClientInfo creates a [PutClientInfo]. The parameters of the URL come
// from the ClientInfo.
//
// It returns an error that joins one [*types.ValidationError] for each
// parameter that is empty, which wraps [types.ErrEmptyValue], and the errors of
// ocpi230http.Encode for the ClientInfo.
func NewPutClientInfo(info types.ClientInfo) (PutClientInfo, error) {
	named, pathErr := newTarget(
		putSection, GetClientInfoFields(partyOf(info)),
	)
	body, bodyErr := ocpi230http.Encode(info)

	err := errors.Join(pathErr, bodyErr)
	if err != nil {
		return PutClientInfo{}, err
	}

	return PutClientInfo{
		target: named, body: body,
		object: ocpi230http.Decoded[types.ClientInfo]{
			Value: info, Unknown: nil,
		},
	}, nil
}

// Method returns "PUT".
func (PutClientInfo) Method() string { return http.MethodPut }

// ClientInfo returns the ClientInfo in the body.
func (p PutClientInfo) ClientInfo() types.ClientInfo { return p.object.Value }

// Unknown returns the fields of a received body that the spec does not name.
func (p PutClientInfo) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// Body returns the JSON of the ClientInfo. For a request that was received, it
// is the JSON as received.
func (p PutClientInfo) Body() json.RawMessage { return slices.Clone(p.body) }

// partyOf returns the party that the ClientInfo is about.
func partyOf(info types.ClientInfo) request.Owner {
	return request.Owner{
		CountryCode: info.CountryCode(), PartyId: info.PartyId(),
	}
}

// readPutClientInfo creates a PutClientInfo from a request that was received.
func readPutClientInfo(
	segments []string, body json.RawMessage,
) (PutClientInfo, error) {
	party, pathErr := request.ReadOwner(putSection, segments)
	object, bodyErr := ocpi230http.Decode[types.ClientInfo](body)

	var matchErr error

	// Without an object there is nothing to compare.
	if bodyErr == nil {
		matchErr = party.Match(putSection, partyOf(object.Value))
	}

	err := errors.Join(pathErr, bodyErr, matchErr)
	if err != nil {
		return PutClientInfo{}, err
	}

	return PutClientInfo{
		target: target{party: party}, object: object, body: slices.Clone(body),
	}, nil
}
