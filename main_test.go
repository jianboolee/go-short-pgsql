package main

import (
	"net/http"
	"net/http/httptest"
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
