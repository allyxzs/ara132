package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoEPagina(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara132" || health["porta"] != float64(1320) {
		t.Fatalf("health inesperado: %v", health)
	}

	respDemo, err := http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer respDemo.Body.Close()
	var demo respostaMapa
	if err := json.NewDecoder(respDemo.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if demo.Metricas.TotalNos != 13 || len(demo.Posicoes) != 13 {
		t.Fatalf("demo inesperada: %+v", demo.Metricas)
	}

	respPagina, err := http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer respPagina.Body.Close()
	pagina, _ := io.ReadAll(respPagina.Body)
	if !strings.Contains(string(pagina), "Mapas Mentais") {
		t.Fatal("página sem o título")
	}
}

func TestPostMapa(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	corpo := `{"mapa":{"titulo":"Prova","filhos":[{"titulo":"Matemática","filhos":[{"titulo":"Frações"}]}]}}`
	resp, err := http.Post(servidor.URL+"/api/mapa", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var dados respostaMapa
	if err := json.NewDecoder(resp.Body).Decode(&dados); err != nil {
		t.Fatal(err)
	}
	if !dados.OK || dados.Metricas.TotalNos != 3 {
		t.Fatalf("resposta inesperada: %+v", dados)
	}

	respRuim, err := http.Post(servidor.URL+"/api/mapa", "application/json",
		strings.NewReader(`{"mapa":{"titulo":""}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer respRuim.Body.Close()
	if respRuim.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400, veio %d", respRuim.StatusCode)
	}
}
