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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1248"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12480`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPlan(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=pt", nil))
	if !strings.Contains(rec.Body.String(), "Café Serra Alta") ||
		!strings.Contains(rec.Body.String(), "rascunho de pedido") {
		t.Fatal("demo pt")
	}
	rec = httptest.NewRecorder()
	body := `{"lang":"es","items":[{"supplier":"Acme","sku":"A","name":"Alpha","stock":0,"min_stock":5,"daily_use":1,"lead_time_days":2,"pack_size":5,"unit_price":10}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"urgent"`) ||
		!strings.Contains(rec.Body.String(), "borrador de pedido") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET plan should 405")
	}
}
