package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoutes(t *testing.T) {
	router := newRouter(newItemStore())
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
		router.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, tc.path)
		var body map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, tc.want, body[tc.key])
	}
}

func TestItemsCRUD(t *testing.T) {
	router := newRouter(newItemStore())

	// List starts empty.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/items", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var items []Item
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &items))
	assert.Empty(t, items)

	// Create an item.
	payload := `{"name":"scanner","description":"SAST target item"}`
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", bytes.NewBufferString(payload))
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	var created Item
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	assert.Equal(t, "scanner", created.Name)
	assert.Equal(t, "SAST target item", created.Description)
	_, err := uuid.Parse(created.ID)
	assert.NoError(t, err)

	// Get the created item.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/items/"+created.ID, nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var fetched Item
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fetched))
	assert.Equal(t, created.ID, fetched.ID)

	// List now contains one item.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/items", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &items))
	assert.Len(t, items, 1)

	// Delete the item.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/items/"+created.ID, nil))
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Get after delete returns 404.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/items/"+created.ID, nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// Delete missing item returns 404.
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/v1/items/"+created.ID, nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestItemsValidationErrors(t *testing.T) {
	router := newRouter(newItemStore())

	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"invalid json", http.MethodPost, "/api/v1/items", `{bad`},
		{"missing name", http.MethodPost, "/api/v1/items", `{"description":"no name"}`},
		{"short name", http.MethodPost, "/api/v1/items", `{"name":"a"}`},
		{"invalid uuid on get", http.MethodGet, "/api/v1/items/not-a-uuid", ""},
		{"invalid uuid on delete", http.MethodDelete, "/api/v1/items/not-a-uuid", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}
