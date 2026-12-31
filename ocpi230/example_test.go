//go:build !functional && !integration

package ocpi230_test

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpihubclientinfo/ocpi230"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a Hub for all its ClientInfo objects, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/hubclientinfo",
	)
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := ocpi230.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/hubclientinfo?limit=100 <nil>
}

// A Hub reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}

// A Hub asks an eMSP for the ClientInfo of a CPO, to check it.
func ExampleNewGetClientInfo() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/hubclientinfo",
	)
	countryCode, _ := types.NewCiString2("NL")
	partyId, _ := types.NewCiString3("ALL")

	request, err := ocpi230.NewGetClientInfo(
		ocpi230.GetClientInfoFields{
			CountryCode: countryCode, PartyId: partyId,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/hubclientinfo/NL/ALL <nil>
}

// A Hub tells an eMSP that a CPO will connect. The URL comes from the
// ClientInfo.
func ExampleNewPutClientInfo() {
	endpoint, _ := types.NewURL(
		"https://www.server.com/ocpi/2.3.0/hubclientinfo",
	)

	info, err := ocpi230http.Decode[types.ClientInfo]([]byte(`{
		"country_code": "NL", "party_id": "ALL", "role": "CPO",
		"status": "PLANNED", "last_updated": "2024-04-02T09:00:00Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := ocpi230.NewPutClientInfo(info.Value)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// PUT https://www.server.com/ocpi/2.3.0/hubclientinfo/NL/ALL <nil>
}

// An eMSP reads a request. The path is the part of the URL after its own
// endpoint URL.
func ExampleParseReceiver() {
	request, err := ocpi230.ParseReceiver(
		http.MethodGet, "/NL/ALL", nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch request := request.(type) {
	case ocpi230.GetClientInfo:
		fmt.Println("retrieve", request.CountryCode(), request.PartyId())
	case ocpi230.PutClientInfo:
		fmt.Println("store", request.ClientInfo().Status())
	default:
		fmt.Println(request.Method())
	}
	// Output:
	// retrieve NL ALL
}
