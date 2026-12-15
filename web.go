package main

import (
	"encoding/json"
	"net/http"
)

const Porta = 5930

func NovoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara593", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		catalogo := CatalogoDemo()
		resumo, _ := Analisar(catalogo)
		escreverJSON(w, map[string]any{"catalogo": catalogo, "resumo": resumo})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Catalogo Catalogo `json:"catalogo"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		resumo, err := Analisar(corpo.Catalogo)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, resumo)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) { escreverJSONStatus(w, http.StatusOK, v) }

func escreverJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
