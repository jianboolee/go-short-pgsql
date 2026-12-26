package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRenderShortLinkNotFoundForBrowser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.EnableUI = true
	defer func() { config = Config{} }()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/missing", nil)
	c.Request.Header.Set("Accept", "text/html")

	renderShortLinkNotFound(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected HTML response, got %q", w.Header().Get("Content-Type"))
	}
	if !strings.Contains(w.Body.String(), "短链接不存在") {
		t.Fatal("expected not found page content")
	}
}

func TestRequestBaseURLWithDomainIncludingScheme(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("DOMAIN", "https://s.21rv.com")
	loadConfig()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/shorten", nil)
	c.Request.Host = "127.0.0.1:8080"

	got := requestBaseURL(c)
	if got != "https://s.21rv.com" {
		t.Fatalf("expected https://s.21rv.com, got %q", got)
	}
}

func TestRequestBaseURLWithDomainWithoutScheme(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("DOMAIN", "s.21rv.com")
	loadConfig()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/shorten", nil)
	c.Request.Host = "127.0.0.1:8080"
	c.Request.Header.Set("X-Forwarded-Proto", "https")

	got := requestBaseURL(c)
	if got != "https://s.21rv.com" {
		t.Fatalf("expected https://s.21rv.com, got %q", got)
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	config = Config{}
	os.Exit(code)
}

func TestEnvBool(t *testing.T) {
	cases := []struct {
		value    string
		fallback bool
		want     bool
	}{
		{"", true, true},
		{"true", false, true},
		{"1", false, true},
		{"yes", false, true},
		{"on", false, true},
		{"false", true, false},
		{"0", true, false},
		{"no", true, false},
		{"off", true, false},
		{"TRUE", false, true},
		{"invalid", true, true},
	}

	for _, tc := range cases {
		t.Setenv("TEST_BOOL", tc.value)
		if got := envBool("TEST_BOOL", tc.fallback); got != tc.want {
			t.Errorf("envBool(%q, %v) = %v, want %v", tc.value, tc.fallback, got, tc.want)
		}
	}
}

func TestEnableUIDefaultFalseHidesPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("ENABLE", "")
	t.Setenv("BASE_PATH", "")
	loadConfig()
	defer func() { config = Config{} }()

	r := setupRouter()

	for _, path := range []string{"/", "/docs", "/create"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusNotFound {
			t.Fatalf("%s: expected status %d, got %d", path, http.StatusNotFound, w.Code)
		}
		if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("%s: expected JSON response, got %q", path, w.Header().Get("Content-Type"))
		}
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("/health: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestRenderShortLinkNotFoundReturnsJSONWhenUIDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("ENABLE", "false")
	t.Setenv("BASE_PATH", "")
	loadConfig()
	defer func() { config = Config{} }()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/missing", nil)
	c.Request.Header.Set("Accept", "text/html")

	renderShortLinkNotFound(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON response, got %q", w.Header().Get("Content-Type"))
	}
}

func TestRenderShortLinkNotFoundForJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.EnableUI = true
	defer func() { config = Config{} }()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/missing", nil)
	c.Request.Header.Set("Accept", "application/json")

	renderShortLinkNotFound(c)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON response, got %q", w.Header().Get("Content-Type"))
	}
	if !strings.Contains(w.Body.String(), `"error":"短链接不存在"`) {
		t.Fatalf("expected JSON error body, got %q", w.Body.String())
	}
}
