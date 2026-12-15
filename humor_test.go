package main

import (
	"strings"
	"testing"
)

func TestAjusteDeFonteEQuebra(t *testing.T) {
	curto := ajustarTexto("oi", 760, 3)
	if curto.Corpo != 64 || len(curto.Linhas) != 1 || curto.Linhas[0] != "OI" {
		t.Errorf("texto curto deveria usar corpo máximo: %+v", curto)
	}
	longo := ajustarTexto("quando você percebe que o episódio que era o último virou a temporada inteira", 760, 3)
	if longo.Corpo >= 64 {
		t.Errorf("texto longo deveria reduzir o corpo: %+v", longo)
	}
	if len(longo.Linhas) > 3 {
		t.Errorf("no máximo 3 linhas: %v", longo.Linhas)
	}
	for _, linha := range longo.Linhas {
		if larguraEstimada(linha, longo.Corpo) > 760 {
			t.Errorf("linha %q estoura a largura no corpo %.0f", linha, longo.Corpo)
		}
	}
	// Determinístico.
	if ajustarTexto("teste de quebra", 300, 2).Corpo != ajustarTexto("teste de quebra", 300, 2).Corpo {
		t.Error("ajuste deve ser determinístico")
	}
}

func TestFormatosDeMemeSVG(t *testing.T) {
	for _, formato := range []string{"impacto", "comparacao", "legenda"} {
		svg, ajTopo, ajBase, err := memeSVG(formato, "Plano A & <teste>", "Plano B")
		if err != nil {
			t.Fatalf("%s: %v", formato, err)
		}
		if !strings.HasPrefix(svg, "<svg") || !strings.HasSuffix(svg, "</svg>\n") {
			t.Errorf("%s: SVG malformado", formato)
		}
		if !strings.Contains(svg, "paint-order=\"stroke\"") {
			t.Errorf("%s: falta o contorno de impacto", formato)
		}
		if strings.Contains(svg, "<teste>") || !strings.Contains(svg, "&lt;TESTE&gt;") {
			t.Errorf("%s: texto do usuário deve ser escapado", formato)
		}
		if ajTopo.Corpo <= 0 || ajBase.Corpo <= 0 {
			t.Errorf("%s: ajustes inválidos", formato)
		}
		// Determinístico byte a byte.
		svg2, _, _, _ := memeSVG(formato, "Plano A & <teste>", "Plano B")
		if svg != svg2 {
			t.Errorf("%s: SVG não determinístico", formato)
		}
	}
	if _, _, _, err := memeSVG("dancinha", "a", "b"); err == nil {
		t.Error("formato desconhecido deveria dar erro")
	}
	comp, _, _, _ := memeSVG("comparacao", "a", "b")
	if !strings.Contains(comp, "PLANO A") || !strings.Contains(comp, "PLANO B") {
		t.Error("comparação deve ter os dois painéis rotulados")
	}
}

func TestAnaliseDaPiadaDemo(t *testing.T) {
	a, err := analisarPiada(piadaDemo)
	if err != nil {
		t.Fatal(err)
	}
	if a.Frases != 2 {
		t.Errorf("frases = %d, esperado 2", a.Frases)
	}
	if !strings.HasPrefix(a.Punchline, "O sofá baixou") {
		t.Errorf("punchline inesperada: %q", a.Punchline)
	}
	if a.Palavras != a.PalavrasSetup+a.PalavrasPunchline {
		t.Error("palavras devem somar setup + punchline")
	}
	if !a.RegraDeTres || len(a.ItensRegraDeTres) != 3 {
		t.Errorf("regra de três deveria ser detectada: %+v", a.ItensRegraDeTres)
	}
	if a.TempoSegundos <= 0 || a.Nota < 0 || a.Nota > 100 {
		t.Errorf("tempo/nota fora da faixa: %v s, nota %d", a.TempoSegundos, a.Nota)
	}
	// Curva: começa baixa, punchline é o pico, riso desce.
	if len(a.Curva) < 4 {
		t.Fatalf("curva curta demais: %+v", a.Curva)
	}
	pico := a.Curva[0]
	for _, p := range a.Curva {
		if p.Tensao > pico.Tensao {
			pico = p
		}
	}
	if pico.Rotulo != "punchline" || pico.Tensao != 1.0 {
		t.Errorf("pico deveria ser a punchline: %+v", pico)
	}
	if a.Curva[len(a.Curva)-1].Rotulo != "riso" {
		t.Error("curva deve terminar no riso")
	}
}

func TestAnaliseCasosLimite(t *testing.T) {
	if _, err := analisarPiada("   "); err == nil {
		t.Error("piada vazia deveria dar erro")
	}
	uma, _ := analisarPiada("Só uma frase sem virada nenhuma aqui")
	if uma.Frases != 1 || uma.PalavrasSetup != 0 {
		t.Errorf("frase única: %+v", uma)
	}
	if len(uma.Dicas) == 0 {
		t.Error("frase única merece dica de estrutura")
	}
	pergunta, _ := analisarPiada("Você conhece o exercício favorito do sofá? É o levantamento de controle remoto.")
	if !pergunta.PerguntaNoSetup {
		t.Error("pergunta no setup deveria ser detectada")
	}
	longa, _ := analisarPiada(strings.Repeat("palavra ", 80) + "fim. Curta.")
	if longa.TempoSegundos <= 25 {
		t.Errorf("piada longa deveria passar de 25 s: %v", longa.TempoSegundos)
	}
}

func TestEstruturasComSemente(t *testing.T) {
	if len(estruturas) != 8 {
		t.Fatalf("banco deveria ter 8 estruturas, tem %d", len(estruturas))
	}
	a := escolherEstrutura(824)
	if escolherEstrutura(824) != a {
		t.Error("mesma semente, mesma estrutura")
	}
	vistas := map[string]bool{}
	for s := uint64(0); s < 64; s++ {
		vistas[escolherEstrutura(s).Nome] = true
	}
	if len(vistas) < 4 {
		t.Errorf("sementes variadas deveriam variar a estrutura: %v", vistas)
	}
	for _, e := range estruturas {
		if e.Nome == "" || e.Molde == "" || e.Exemplo == "" || e.Quando == "" {
			t.Errorf("estrutura incompleta: %+v", e)
		}
	}
}

func TestCalendarioDePostagem(t *testing.T) {
	semana := calendarioPostagem(824)
	if len(semana) != 7 {
		t.Fatalf("semana com %d dias", len(semana))
	}
	if semana[0].Dia != "segunda" || semana[6].Dia != "domingo" {
		t.Errorf("dias fora de ordem: %+v", semana)
	}
	for _, dia := range semana {
		if dia.Formato == "" || dia.Horario == "" || dia.Tema == "" {
			t.Errorf("dia incompleto: %+v", dia)
		}
	}
	outra := calendarioPostagem(825)
	if outra[0].Tema == semana[0].Tema {
		t.Error("semente diferente deveria girar os temas")
	}
	if calendarioPostagem(824)[3] != semana[3] {
		t.Error("calendário deve ser determinístico")
	}
}

func TestDemoDeterministica(t *testing.T) {
	a := relatorioDemo()
	if a != relatorioDemo() {
		t.Error("demo não determinística")
	}
	for _, trecho := range []string{"Meme de impacto", "Piada analisada", "regra de três: sim",
		"Estrutura da semente 824", "Calendário de postagem", "curva de timing"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo deveria conter %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Error("gráfico não determinístico")
	}
	for _, trecho := range []string{"Curva de timing", "polyline", "punchline", "pausa", "riso"} {
		if !strings.Contains(svg, trecho) {
			t.Errorf("gráfico deveria conter %q", trecho)
		}
	}
}
