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
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara593"`) ||
		!strings.Contains(rec.Body.String(), `"porta":5930`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var corpo struct {
		Catalogo Catalogo `json:"catalogo"`
		Resumo   Resumo   `json:"resumo"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo.Resumo.TotalPecas != 3 || len(corpo.Catalogo.Lances) != 5 {
		t.Fatalf("demo: %+v", corpo.Resumo)
	}
}

func TestAnalisarEndpoint(t *testing.T) {
	dados, _ := json.Marshal(map[string]any{"catalogo": CatalogoDemo()})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(string(dados)))
	NovoServidor().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pecasAcimaDoTeto":1`) {
		t.Fatalf("analisar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON inválido deveria dar 400, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET deveria dar 405, deu %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	corpo := rec.Body.String()
	for _, trecho := range []string{"ARA 593", "plaqueta", "martelo", "não avalia autenticidade nem valor", "127.0.0.1:5930"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	NovoServidor().ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != 404 {
		t.Fatalf("rota desconhecida: %d", rec.Code)
	}
}
