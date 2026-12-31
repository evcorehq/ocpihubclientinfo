//go:build !unit && !integration

package ocpi230_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/evcorehq/ocpihubclientinfo/ocpi230"
)

// A connected party reads the requests of a Hub. http.StripPrefix removes the
// path of the endpoint URL.
func ExampleReadReceiverRequest() {
	const (
		maxBody      = 1 << 20
		endpointPath = "/ocpi/2.3.0/hubclientinfo"
	)

	handler := http.StripPrefix(endpointPath, http.HandlerFunc(
		func(writer http.ResponseWriter, received *http.Request) {
			received.Body = http.MaxBytesReader(writer, received.Body, maxBody)

			request, err := ocpi230.ReadReceiverRequest(received)
			if err != nil {
				fmt.Println(err)

				return
			}

			if request, ok := request.(ocpi230.GetClientInfo); ok {
				fmt.Println(
					request.CountryCode(), request.PartyId(),
				)
			}
		},
	))

	received := httptest.NewRequestWithContext(
		context.Background(), http.MethodGet,
		endpointPath+"/NL/ALL", nil,
	)
	received.Header.Set("Content-Type", "application/json")

	handler.ServeHTTP(httptest.NewRecorder(), received)
	// Output:
	// NL ALL
}
