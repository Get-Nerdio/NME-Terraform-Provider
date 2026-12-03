package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

type testGeneratedSecuritySource struct{}

func (testGeneratedSecuritySource) OAuth2(context.Context, nmeapi.OperationName, *nmeapi.Client) (nmeapi.OAuth2, error) {
	return nmeapi.OAuth2{Token: "test-token"}, nil
}

func newTestGeneratedClient(t *testing.T, handler http.HandlerFunc) *nmeapi.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := nmeapi.NewClient(server.URL, testGeneratedSecuritySource{})
	if err != nil {
		t.Fatal(err)
	}
	return client
}
