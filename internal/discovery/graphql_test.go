package discovery

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverGraphQL(t *testing.T) {
	// Mock GraphQL server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"__schema":{"types":[{"name":"Query","kind":"OBJECT"}],"queryType":{"fields":[{"name":"hello","type":{"name":"String"}}]}}}}`))
	}))
	defer server.Close()

	schema, err := DiscoverGraphQL(server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.Queries) == 0 || schema.Queries[0].Name != "hello" {
		t.Error("expected 'hello' query")
	}
}

func TestDiscoverGraphQL_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer server.Close()

	_, err := DiscoverGraphQL(server.URL, nil)
	if err == nil {
		t.Error("expected error on 500")
	}
}
