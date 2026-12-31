package ocpi230

import (
	"encoding/json"
	"net/http"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const getSection = "Hub Client Info, Receiver Interface, GET Method"

// target is the ClientInfo that a request to the Receiver Interface names, by
// the party that it is about.
type target struct {
	party request.Owner
}

// newTarget returns the target that fields name. It returns an error for each
// parameter that is empty.
func newTarget(section string, fields GetClientInfoFields) (target, error) {
	named := target{party: request.Owner(fields)}

	err := request.Require(section, named.party.Parameters()...)
	if err != nil {
		return target{}, err
	}

	return named, nil
}

// CountryCode returns the parameter country_code.
func (t target) CountryCode() types.CiString2 { return t.party.CountryCode }

// PartyId returns the parameter party_id.
func (t target) PartyId() types.CiString3 { return t.party.PartyId }

// URL returns the URL of the request. See [Request].
func (t target) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, t.party.Parameters(), nil)
}

func (target) sealed() {}

// GetClientInfoFields holds the fields of a [GetClientInfo].
type GetClientInfoFields struct {
	// CountryCode is country_code, required: "Country code of the requested
	// ClientInfo object."
	CountryCode types.CiString2
	// PartyId is party_id, required: "Party ID (Provider ID) of the requested
	// ClientInfo object."
	PartyId types.CiString3
}

// GetClientInfo is the request of a Hub for a ClientInfo object in the system
// of a connected party, on the Receiver Interface.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, Receiver Interface, GET Method.
type GetClientInfo struct {
	target
}

// NewGetClientInfo creates a [GetClientInfo]. It returns an error that joins
// one [*types.ValidationError] for each parameter that is empty, which wraps
// [types.ErrEmptyValue].
func NewGetClientInfo(fields GetClientInfoFields) (GetClientInfo, error) {
	named, err := newTarget(getSection, fields)

	return GetClientInfo{target: named}, err
}

// Method returns "GET".
func (GetClientInfo) Method() string { return http.MethodGet }

// Body returns nil: a GET request has no body.
func (GetClientInfo) Body() json.RawMessage { return nil }

// readGetClientInfo creates a GetClientInfo from a request that was received.
func readGetClientInfo(segments []string) (GetClientInfo, error) {
	party, err := request.ReadOwner(getSection, segments)

	return GetClientInfo{target: target{party: party}}, err
}
