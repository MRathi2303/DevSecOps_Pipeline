package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	mux := newMux()
	cases := []struct {
		path string
		key  string
		want string
	}{
		{"/", "message", "hello from sample-app"},
		{"/healthz", "status", "ok"},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: got status %d, want %d", tc.path, rec.Code, http.StatusOK)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: decode JSON: %v", tc.path, err)
		}
		if body[tc.key] != tc.want {
			t.Fatalf("%s: got %q=%q, want %q", tc.path, tc.key, body[tc.key], tc.want)
		}
	}
}
