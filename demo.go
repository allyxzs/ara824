package main

// Demonstração fixa e determinística: um meme de impacto, uma piada
// analisada, a estrutura da semente 824 e o calendário da semana.

import (
	"fmt"
	"strings"
)

const (
	memeTopoDemo = "Eu disse que ia dormir cedo"
	memeBaseDemo = "Só mais um episódio (eram 3h da manhã)"
	piadaDemo    = "Eu entrei na academia, comprei tênis novo e baixei três aplicativos de treino. O sofá baixou um: me chamar pelo nome."
	sementeDemo  = 824
)

func relatorioDemo() string {
	var b strings.Builder
	b.WriteString("ARA 824 — Humor & Memes · demonstração\n\n")

	_, ajTopo, ajBase, _ := memeSVG("impacto", memeTopoDemo, memeBaseDemo)
	fmt.Fprintf(&b, "Meme de impacto (SVG 820×460):\n")
	fmt.Fprintf(&b, "  topo: %q → corpo %.0f, %d linha(s): %s\n",
		memeTopoDemo, ajTopo.Corpo, len(ajTopo.Linhas), strings.Join(ajTopo.Linhas, " / "))
	fmt.Fprintf(&b, "  base: %q → corpo %.0f, %d linha(s): %s\n\n",
		memeBaseDemo, ajBase.Corpo, len(ajBase.Linhas), strings.Join(ajBase.Linhas, " / "))

	a, _ := analisarPiada(piadaDemo)
	fmt.Fprintf(&b, "Piada analisada:\n  %s\n", a.Texto)
	fmt.Fprintf(&b, "  setup (%d palavras): %s\n", a.PalavrasSetup, a.Setup)
	fmt.Fprintf(&b, "  punchline (%d palavras, %s%% do total): %s\n",
		a.PalavrasPunchline, fmtBR(a.ProporcaoPunch*100, 0), a.Punchline)
	if a.RegraDeTres {
		fmt.Fprintf(&b, "  regra de três: sim — %s\n", strings.Join(a.ItensRegraDeTres, " · "))
	} else {
		b.WriteString("  regra de três: não\n")
	}
	fmt.Fprintf(&b, "  %d palavras em %d frases, %d pausa(s), entrega estimada em %s s\n",
		a.Palavras, a.Frases, a.Pausas, fmtBR(a.TempoSegundos, 1))
	fmt.Fprintf(&b, "  nota %d/100 — %s\n", a.Nota, a.Veredito)
	for _, d := range a.Dicas {
		fmt.Fprintf(&b, "  dica: %s\n", d)
	}
	b.WriteString("  curva de timing: ")
	partes := make([]string, len(a.Curva))
	for i, p := range a.Curva {
		partes[i] = fmt.Sprintf("%s %s s (%s)", p.Rotulo, fmtBR(p.Segundo, 1), fmtBR(p.Tensao, 2))
	}
	b.WriteString(strings.Join(partes, " → ") + "\n\n")

	e := escolherEstrutura(sementeDemo)
	fmt.Fprintf(&b, "Estrutura da semente %d: %s\n  molde: %s\n  exemplo: %s\n  quando usar: %s\n\n",
		sementeDemo, e.Nome, e.Molde, e.Exemplo, e.Quando)

	b.WriteString("Calendário de postagem da semana (semente 824):\n")
	for _, dia := range calendarioPostagem(sementeDemo) {
		fmt.Fprintf(&b, "  %-8s %s · %-11s · %s\n", dia.Dia, dia.Horario, dia.Formato, dia.Tema)
	}
	b.WriteString("\nTudo local e determinístico: sem nuvem, sem conta, sem rede.\n")
	return b.String()
}
