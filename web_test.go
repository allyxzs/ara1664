package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1664"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"score"`) {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	body := strings.NewReader(`{"fraction_modern_percent":50,"uncertainty_percent":1.5,"reservoir_years":0}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analyze", body)
	req.Header.Set("Content-Type", "application/json")
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"verdict"`) {
		t.Fatalf("analyze = %d %s", rec.Code, rec.Body.String())
	}
}

func TestPageEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "I18N") {
		t.Fatalf("page = %d", rec.Code)
	}
}
