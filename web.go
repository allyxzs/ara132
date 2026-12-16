package main

// web.go — servidor HTTP local do ARA 132, só em 127.0.0.1:1320.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 1320
const limiteCorpo = 1024 * 1024

type respostaMapa struct {
	OK       bool      `json:"ok"`
	Mapa     *No       `json:"mapa,omitempty"`
	Metricas Metricas  `json:"metricas"`
	Posicoes []Posicao `json:"posicoes"`
	Esboco   string    `json:"esboco"`
}

func analisarMapa(mapa *No) (respostaMapa, error) {
	if err := Validar(mapa); err != nil {
		return respostaMapa{}, err
	}
	return respostaMapa{
		OK:       true,
		Mapa:     mapa,
		Metricas: CalcularMetricas(mapa),
		Posicoes: LayoutRadial(mapa, 500, 500, 150),
		Esboco:   EsbocoMarkdown(mapa),
	}, nil
}

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, http.StatusNotFound, map[string]any{"ok": false, "erro": "rota não encontrada"})
			return
		}
		if r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Header().Set("cache-control", "no-store")
		_, _ = io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara132", "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resposta, err := analisarMapa(mapaDemo())
		if err != nil {
			responderJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, resposta)
	})
	mux.HandleFunc("/api/mapa", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "erro": "método não permitido"})
			return
		}
		var entrada struct {
			Mapa *No `json:"mapa"`
		}
		decodificador := json.NewDecoder(io.LimitReader(r.Body, limiteCorpo))
		if err := decodificador.Decode(&entrada); err != nil || entrada.Mapa == nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{
				"ok": false, "erro": "esperado {\"mapa\": {\"titulo\": ..., \"filhos\": [...]}}",
			})
			return
		}
		resposta, err := analisarMapa(entrada.Mapa)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, resposta)
	})
	return mux
}

func servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", portaPadrao)
	fmt.Printf("ARA 132 · Mapas Mentais em http://%s (só local, Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
