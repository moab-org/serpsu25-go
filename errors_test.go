package serpsu25

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIError_ParsedFromGlobalErrorModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		w.Write([]byte(`{"errorMessage":"bad","errorTracingId":"abc-1","invalidData":[{"error":"x"}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", WithBaseURL(srv.URL))
	err := c.do(t.Context(), http.MethodGet, "/ping", nil, nil, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %v", err)
	}
	if apiErr.StatusCode != 400 || apiErr.Message != "bad" || apiErr.TracingID != "abc-1" {
		t.Fatalf("unexpected: %+v", apiErr)
	}
	if len(apiErr.InvalidData) == 0 {
		t.Fatal("want raw invalidData")
	}
}
