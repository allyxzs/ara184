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
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 200 || corpo["ok"] != true || corpo["agente"] != "ara184" || corpo["porta"] != float64(1840) {
		t.Fatalf("health inesperado: %d %v", rec.Code, corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Carro") ||
		!strings.Contains(rec.Body.String(), "medidor") {
		t.Fatal("página inesperada")
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil || rel.Vencidos != 1 {
		t.Fatalf("demo API: %v %+v", err, rel)
	}
}

func TestPostAnalisar(t *testing.T) {
	corpo := `{"veiculo":"Teste","km_atual":10000,"itens":[{"nome":"Óleo","ultimo_km":9000,"intervalo_km":500,"custo_estimado":100}],"sinais":["fumaça azul"]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || rel.Vencidos != 1 || len(rel.Alertas) != 1 || rel.Alertas[0].Gravidade != "urgente" {
		t.Fatalf("POST inesperado: %d %+v", rec.Code, rel)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{x")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST inválido deveria ser 400, foi %d", rec.Code)
	}
}
