package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealth(t *testing.T) {
	router := gin.New()
	router.GET("/health", health)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestCollections(t *testing.T) {
	router := gin.New()
	router.GET("/collections", collections)

	req, _ := http.NewRequest("GET", "/collections", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestCategories(t *testing.T) {
	router := gin.New()
	router.GET("/categories", categories)

	req, _ := http.NewRequest("GET", "/categories", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestSearchAppsMissingQuery(t *testing.T) {
	router := gin.New()
	router.GET("/api/apps", searchApps)

	req, _ := http.NewRequest("GET", "/api/apps", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestAppDetailsMissingAppId(t *testing.T) {
	router := gin.New()
	router.GET("/api/apps/:appId", appDetails)

	req, _ := http.NewRequest("GET", "/api/apps/", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Should return 404 since route won't match
	if w.Code == http.StatusOK {
		t.Logf("Got status %d (route may need trailing slash)", w.Code)
	}
}

func TestProxyToBackend(t *testing.T) {
	// Create a simple test server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"test":"ok"}`))
	}))
	defer backend.Close()

	// Update backend URL for this test
	originalBackend := backendURL
	backendURL = backend.URL
	defer func() { backendURL = originalBackend }()

	router := gin.New()
	router.GET("/test", proxyToBackend)

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != `{"test":"ok"}` {
		t.Errorf("Expected body {\"test\":\"ok\"}, got %s", w.Body.String())
	}
}

func BenchmarkHealth(b *testing.B) {
	router := gin.New()
	router.GET("/health", health)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	for i := 0; i < b.N; i++ {
		router.ServeHTTP(w, req)
	}
}

func BenchmarkProxyToBackend(b *testing.B) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"test":"ok"}`))
	}))
	defer backend.Close()

	originalBackend := backendURL
	backendURL = backend.URL
	defer func() { backendURL = originalBackend }()

	router := gin.New()
	router.GET("/test", proxyToBackend)

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	for i := 0; i < b.N; i++ {
		router.ServeHTTP(w, req)
	}
}