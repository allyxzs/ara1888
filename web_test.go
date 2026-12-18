package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1888"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide",
		strings.NewReader(`{"country":"BR","situation":"restaurant","bill":120,"quality":"ok","lang":"pt"}`)))
	if rec.Code != 200 {
		t.Fatalf("guide = %d %s", rec.Code, rec.Body.String())
	}
}

func TestI18nDictionariesSameKeys(t *testing.T) {
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(dicionariosJSON), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("languages = %d", len(dicts))
	}
	en := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(en) {
			t.Fatalf("%s keys %d != en %d", lang, len(dicts[lang]), len(en))
		}
		for k, v := range dicts[lang] {
			if _, ok := en[k]; !ok || strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s missing/empty", lang, k)
			}
		}
	}
	html := PaginaHTML()
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1888-lang") || "en"`, `<html lang="en">`} {
		if !strings.Contains(html, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	if strings.Contains(html, "https://") {
		t.Fatal("external resource in page")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		head := string(data)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(data), "127.0.0.1:18880") {
			t.Fatalf("%s missing port", f)
		}
	}
}

var _ = http.MethodGet
