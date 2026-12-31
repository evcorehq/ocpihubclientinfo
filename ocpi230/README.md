# ocpi230

```go
import "github.com/evcorehq/ocpihubclientinfo/ocpi230"
```

Package ocpi230 has the requests of the Hub Client Info module of OCPI 2.3.0
Edition 2: their method, URL, parameters and body. With the package message of
ocpi230http it reads and writes complete HTTP messages.

A Hub tells each connected party the status of the connection of the others. The
Hub owns the objects.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#hdr-Responses)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#hdr-Errors)

## Example

A Hub asks an eMSP for the ClientInfo of a CPO, to check it.

```go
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
```

Output:

```text
GET https://www.server.com/ocpi/2.3.0/hubclientinfo/NL/ALL <nil>
```

## GetClientInfoFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CountryCode` | `types.CiString2` | CountryCode is country_code, required: "Country code of the requested ClientInfo object." |
| `PartyId` | `types.CiString3` | PartyId is party_id, required: "Party ID (Provider ID) of the requested ClientInfo object." |

## Reference

| Name | What it is |
| --- | --- |
| [`GetClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#GetClientInfo) | GetClientInfo is the request of a Hub for a ClientInfo object in the system of a connected party, on the Receiver Interface. |
| [`NewGetClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#NewGetClientInfo) | NewGetClientInfo creates a GetClientInfo. |
| [`GetClientInfoFields`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#GetClientInfoFields) | GetClientInfoFields holds the fields of a GetClientInfo. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#GetList) | GetList is the request for a page of the ClientInfo objects of a Hub, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface with ParseSender. |
| [`PutClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#PutClientInfo) | PutClientInfo is the request of a Hub to push a new or updated ClientInfo object to a connected party, on the Receiver Interface. |
| [`NewPutClientInfo`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#NewPutClientInfo) | NewPutClientInfo creates a PutClientInfo. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#Request) | Request is a request of the Hub Client Info module. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface: a GetClientInfo or a PutClientInfo. |
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface with ParseReceiver. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpihubclientinfo/ocpi230).
This package is part of [`ocpihubclientinfo`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
