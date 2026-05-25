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

func TestRenderShortLinkNotFoundForJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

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
