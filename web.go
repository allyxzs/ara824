package main

// Servidor do palco: escuta SÓ em 127.0.0.1, sem log de acesso e com
// Cache-Control: no-store. Nada sai da máquina.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const portaPadrao = 8240

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiSaude)
	mux.HandleFunc("/api/saude", apiSaude)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/meme", apiMeme)
	mux.HandleFunc("/api/piada", apiPiada)
	mux.HandleFunc("/api/estrutura", apiEstrutura)
	mux.HandleFunc("/api/calendario", apiCalendario)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 824 — Humor & Memes: palco aceso em http://127.0.0.1:%d (só nesta máquina; Ctrl+C apaga o foco)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func exigirMetodo(w http.ResponseWriter, r *http.Request, metodo string) bool {
	if r.Method != metodo {
		w.Header().Set("Allow", metodo)
		erroJSON(w, http.StatusMethodNotAllowed, "use "+metodo+" nesta rota")
		return false
	}
	return true
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada neste palco")
		return
	}
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML))
}

func apiSaude(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"agente":  "ARA 824 — Humor & Memes",
		"versao":  versao,
		"local":   true,
		"porta":   portaPadrao,
		"privado": "memes e piadas são gerados na sua máquina e não são gravados",
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	analise, _ := analisarPiada(piadaDemo)
	_, ajTopo, ajBase, _ := memeSVG("impacto", memeTopoDemo, memeBaseDemo)
	escreverJSON(w, http.StatusOK, map[string]any{
		"meme":       map[string]any{"topo": memeTopoDemo, "base": memeBaseDemo, "ajuste_topo": ajTopo, "ajuste_base": ajBase},
		"piada":      analise,
		"estrutura":  escolherEstrutura(sementeDemo),
		"calendario": calendarioPostagem(sementeDemo),
	})
}

func apiMeme(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodPost) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var corpo struct {
		Formato string `json:"formato"`
		Topo    string `json:"topo"`
		Base    string `json:"base"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpo); err != nil {
		erroJSON(w, http.StatusBadRequest, `JSON inválido: esperado {"formato":"impacto","topo":"...","base":"..."}`)
		return
	}
	if corpo.Formato == "" {
		corpo.Formato = "impacto"
	}
	svg, ajTopo, ajBase, err := memeSVG(corpo.Formato, corpo.Topo, corpo.Base)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"formato": corpo.Formato, "svg": svg,
		"ajuste_topo": ajTopo, "ajuste_base": ajBase,
	})
}

func apiPiada(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodPost) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	var corpo struct {
		Texto *string `json:"texto"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&corpo); err != nil || corpo.Texto == nil {
		erroJSON(w, http.StatusBadRequest, `JSON inválido: esperado {"texto":"setup. punchline."}`)
		return
	}
	analise, err := analisarPiada(*corpo.Texto)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, analise)
}

func sementeDaQuery(r *http.Request) uint64 {
	if v, err := strconv.ParseUint(r.URL.Query().Get("seed"), 10, 64); err == nil {
		return v
	}
	return sementeDemo
}

func apiEstrutura(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, escolherEstrutura(sementeDaQuery(r)))
}

func apiCalendario(w http.ResponseWriter, r *http.Request) {
	if !exigirMetodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{"calendario": calendarioPostagem(sementeDaQuery(r))})
}
