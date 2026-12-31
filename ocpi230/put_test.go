//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpihubclientinfo/ocpi230"
)

const (
	infoJSON = `{"country_code":"NL","party_id":"ALL","role":"CPO",` +
		`"status":"PLANNED","last_updated":"2024-04-02T09:00:00Z"}`

	once = 1
)

// newClientInfo returns the ClientInfo in text.
func newClientInfo(tb testing.TB, text string) types.ClientInfo {
	tb.Helper()

	return must[ocpi230http.Decoded[types.ClientInfo]](tb)(
		ocpi230http.Decode[types.ClientInfo](json.RawMessage(text)),
	).Value
}

func TestPutClientInfo_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[ocpi230.PutClientInfo](t)(
		ocpi230.NewPutClientInfo(newClientInfo(t, infoJSON)),
	)
	checkRequest(t, sent, http.MethodPut, infoPath, string(sent.Body()))
	checkReceived(t, sent, infoPath)

	if !reflect.DeepEqual(
		newClientInfo(t, string(sent.Body())), newClientInfo(t, infoJSON),
	) {
		t.Errorf("got %s", sent.Body())
	}
}

func TestPutClientInfo_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	const path = "/nl/all"

	body := strings.Replace(infoJSON, `{`, `{ "vendor": 1, `, once)

	// The case of an identifier makes no difference.
	received := must[ocpi230.Request](t)(
		ocpi230.ParseReceiver(
			http.MethodPut, path, []byte(body),
		),
	)
	checkRequest(t, received, http.MethodPut, path, body)

	got, isPut := received.(ocpi230.PutClientInfo)
	if !isPut ||
		!reflect.DeepEqual(got.ClientInfo(), newClientInfo(t, infoJSON)) {
		t.Errorf("got %v", received)
	}

	checkUnknownCopied(t, got.Unknown)
}

func TestPutClientInfo_RefusesAnotherObject(t *testing.T) {
	t.Parallel()

	for path, names := range map[string][]string{
		"/BE/BEC": {countryCodeName, partyIdName},
		"/NL/TNM": {partyIdName},
		"/BE/ALL": {countryCodeName},
		// A parameter that is wrong is not compared too.
		"/NLD/ALL": {countryCodeName},
	} {
		got, err := ocpi230.ParseReceiver(
			http.MethodPut, path, []byte(infoJSON),
		)
		checkRefused(t, got, err, types.ErrInvalidValue)
		checkFaults(t, err, types.ErrInvalidValue, names...)
	}
}

func TestPutClientInfo_NeedsAValidClientInfo(t *testing.T) {
	t.Parallel()

	_, err := ocpi230.NewPutClientInfo(
		types.ClientInfo{},
	)
	checkFaults(
		t, err, types.ErrEmptyValue, countryCodeName, partyIdName,
		"role", "status",
	)

	got, err := ocpi230.ParseReceiver(
		http.MethodPut, infoPath, nil,
	)
	checkRefused(t, got, err, ocpi230http.ErrInvalidJSON)

	got, err = ocpi230.ParseReceiver(
		http.MethodPut, "/NL/", []byte(`{}`),
	)
	checkRefused(t, got, err, types.ErrEmptyValue)
}

// checkUnknownCopied fails the test unless a request returns the one unknown
// field vendor, and keeps it when a caller changes the result.
func checkUnknownCopied(
	t *testing.T, unknown func() []ocpi230http.UnknownField,
) {
	t.Helper()

	const twice = 2

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: json.RawMessage("1")},
	}

	for range twice {
		got := unknown()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		for _, field := range got {
			clear(field.Value)
		}
	}
}
