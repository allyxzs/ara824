package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestSaudeEPagina(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var saude map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &saude); err != nil {
		t.Fatal(err)
	}
	if saude["status"] != "ok" || saude["porta"] != float64(8240) {
		t.Errorf("health inesperado: %v", saude)
	}
	pagina := pedir(t, http.MethodGet, "/", "")
	if pagina.Code != http.StatusOK {
		t.Fatalf("página: %d", pagina.Code)
	}
	html := pagina.Body.String()
	for _, trecho := range []string{"Humor", "banquinho", "microfone", "Gerador de meme", "Analisador de piada"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página deveria conter %q", trecho)
		}
	}
	if strings.Contains(html, "https://cdn") || strings.Contains(html, "http://cdn") {
		t.Error("página não pode usar CDN")
	}
}

func TestAPIDemoMemePiada(t *testing.T) {
	demo := pedir(t, http.MethodGet, "/api/demo", "")
	if demo.Code != http.StatusOK || !strings.Contains(demo.Body.String(), "calendario") {
		t.Errorf("demo: %d %s", demo.Code, demo.Body.String()[:80])
	}
	meme := pedir(t, http.MethodPost, "/api/meme",
		`{"formato":"impacto","topo":"Eu disse que ia dormir cedo","base":"Só mais um episódio"}`)
	if meme.Code != http.StatusOK {
		t.Fatalf("meme: %d %s", meme.Code, meme.Body.String())
	}
	var respostaMeme struct {
		SVG        string `json:"svg"`
		AjusteTopo Ajuste `json:"ajuste_topo"`
	}
	if err := json.Unmarshal(meme.Body.Bytes(), &respostaMeme); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(respostaMeme.SVG, "<svg") || respostaMeme.AjusteTopo.Corpo <= 0 {
		t.Errorf("resposta do meme inesperada: corpo %.0f", respostaMeme.AjusteTopo.Corpo)
	}
	piada := pedir(t, http.MethodPost, "/api/piada", `{"texto":"`+piadaDemo+`"}`)
	if piada.Code != http.StatusOK {
		t.Fatalf("piada: %d", piada.Code)
	}
	var analise AnalisePiada
	if err := json.Unmarshal(piada.Body.Bytes(), &analise); err != nil {
		t.Fatal(err)
	}
	if !analise.RegraDeTres || analise.Nota <= 0 {
		t.Errorf("análise inesperada: %+v", analise)
	}
	estrutura := pedir(t, http.MethodGet, "/api/estrutura?seed=824", "")
	if estrutura.Code != http.StatusOK || !strings.Contains(estrutura.Body.String(), "nome") {
		t.Errorf("estrutura: %d", estrutura.Code)
	}
}

func TestAPIErros(t *testing.T) {
	if rec := pedir(t, http.MethodGet, "/api/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota inexistente: %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/api/meme", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET em /api/meme: %d", rec.Code)
	}
	if rec := pedir(t, http.MethodPost, "/api/meme", `{"formato":"dancinha"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("formato ruim: %d", rec.Code)
	}
	if rec := pedir(t, http.MethodPost, "/api/piada", `{"texto":""}`); rec.Code != http.StatusBadRequest {
		t.Errorf("piada vazia: %d", rec.Code)
	}
	if rec := pedir(t, http.MethodPost, "/api/piada", `{quebrado`); rec.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado: %d", rec.Code)
	}
}
