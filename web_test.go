package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	manipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var dados map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados["ok"] != true || dados["agente"] != "ara968" ||
		dados["porta"] != float64(9680) || dados["simulacao_rotulada"] != true {
		t.Fatalf("health inesperado: %v", dados)
	}
}

func TestDemoEPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	manipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if !r.SimulacaoRotulada || len(r.Boias) != 8 {
		t.Fatalf("demo inesperada: %+v", r)
	}
	rec = httptest.NewRecorder()
	manipulador().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	pagina := rec.Body.String()
	if !strings.Contains(pagina, "carta náutica") ||
		!strings.Contains(pagina, "Simulação rotulada") {
		t.Fatal("página sem carta/rótulo")
	}
	if strings.Contains(pagina, "https://") {
		t.Fatal("página não pode referenciar rede externa")
	}
}

func TestPostMonitorarEErro(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/monitorar",
		strings.NewReader(`{"aquecimento_c": 2.5}`))
	manipulador().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Params.AquecimentoC != 2.5 {
		t.Fatalf("params não aplicados: %+v", r.Params)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/monitorar",
		strings.NewReader(`{"boias": 99}`))
	manipulador().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}
