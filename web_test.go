package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoEPagina(t *testing.T) {
	h := novoHandler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) ||
		!strings.Contains(rec.Body.String(), `"porta":9880`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "total_fragmentos") {
		t.Fatalf("demo: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Arqueologia Digital") {
		t.Fatalf("página: %d", rec.Code)
	}
}

func TestPostEscavar(t *testing.T) {
	h := novoHandler()
	corpo, _ := json.Marshal(SitioDemo())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/escavar", strings.NewReader(string(corpo))))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total_fragmentos":15`) {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/escavar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("json quebrado: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("404 esperado: %d", rec.Code)
	}
}
