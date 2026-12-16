package main

// Servidor local do ARA 968 (só 127.0.0.1, só stdlib).

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	corpo, _ := json.Marshal(valor)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

func manipulador() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota desconhecida"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara968", "nome": "Oceanos Inteligentes",
			"porta": portaPadrao, "simulacao_rotulada": true,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := monitorar(paramsDemo())
		escreverJSON(w, http.StatusOK, res)
	})
	mux.HandleFunc("/api/monitorar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed,
				map[string]string{"erro": "use POST"})
			return
		}
		p := paramsDemo()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024))
		if err := dec.Decode(&p); err != nil {
			escreverJSON(w, http.StatusBadRequest,
				map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		res, err := monitorar(p)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, res)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 968 — carta náutica em http://127.0.0.1:%d (só nesta máquina)\n", porta)
	fmt.Println("Simulação rotulada: boias fictícias, nenhum dado real.")
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), manipulador())
}
