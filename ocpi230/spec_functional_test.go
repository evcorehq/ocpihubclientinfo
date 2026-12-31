//go:build !unit && !integration

package ocpi230_test

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpihubclientinfo/ocpi230"
)

const (
	allExamples = -1
	moduleName  = "/hubclientinfo"
)

// TestSpecURLs reads every example URL of the Sender Interface in the Hub
// Client Info chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists    = 4
		urlGroup = 1
	)

	chapter := readChapter(t)

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(chapter, allExamples)
	if len(examples) != lists {
		t.Errorf("got %d examples, want %d", len(examples), lists)
	}

	for _, example := range examples {
		checkURL(t, example[urlGroup])
	}
}

// checkURL reads the example URL in text and builds it again. The parameters
// can be in another order, each date gets a "Z", and a "/" at the end of the
// path is not kept.
func checkURL(t *testing.T, text string) {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	got, err := ocpi230.ParseSender(
		http.MethodGet, path, want.Query(),
	)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	before, _, _ := strings.Cut(text, moduleName)

	endpoint, err := types.NewURL(before + moduleName)
	if err != nil {
		t.Fatal(err)
	}

	expected := endpoint.Value() + "?" + withZone(want.Query()).Encode()

	built, err := got.URL(endpoint)
	if err != nil || built != expected {
		t.Errorf("got %s, %v, want %s", built, err, expected)
	}
}

// withZone returns query with a "Z" at the end of each date.
func withZone(query url.Values) url.Values {
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, query.Get(name)+"Z")
		}
	}

	return query
}

// readChapter returns the text of the Hub Client Info chapter.
func readChapter(t *testing.T) string {
	t.Helper()

	chapter, err := os.ReadFile("testdata/spec/mod_hub_client_info.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	return string(chapter)
}

// TestSpecPut reads the example of the PUT. It is not valid JSON, because it
// has a comma after its last field. Without that comma, it still has no
// last_updated, which is required. With one, it is a PUT.
func TestSpecPut(t *testing.T) {
	t.Parallel()

	const (
		pathGroup = 1
		bodyGroup = 2
	)

	example := regexp.MustCompile(
		`(?s)PUT To URL: https://\S+/clientinfo(\S+)\s+(\{.*?),\s+}`,
	).FindStringSubmatch(readChapter(t))
	if example == nil {
		t.Fatal("the chapter has no example of a PUT")
	}

	path, fields := example[pathGroup], example[bodyGroup]

	for body, want := range map[string]error{
		fields + ",}": ocpi230http.ErrInvalidJSON,
		fields + "}":  types.ErrEmptyValue,
		fields + `,"last_updated":"2024-04-02T09:00:00Z"}`: nil,
	} {
		_, err := ocpi230.ParseReceiver(
			http.MethodPut, path, []byte(body),
		)
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", body, err, want)
		}
	}
}
