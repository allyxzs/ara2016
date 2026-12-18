package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{"/api/health": `"agente":"ara2016"`, "/api/demo": `"agent":"ara2016"`, "/": "ARA 2016"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) { t.Fatalf("%s %d %s", path, rec.Code, rec.Body.String()) }
	}
}
func TestPost(t *testing.T) {
	body := `{"items":[{"name":"x","benefit_pct":1,"privacy_risk_pct":1,"dignity_pct":1,"monthly_cost":1}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/scenarios", strings.NewReader(body)))
	if rec.Code != http.StatusOK { t.Fatalf("post %d %s", rec.Code, rec.Body.String()) }
}
