package main

// assets/grafico.svg gerado pelo próprio código: a curva de timing da
// piada de demonstração (tensão do setup, pausa, punchline e riso)
// sobre a parede de tijolos do palco, determinístico byte a byte.

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	a, _ := analisarPiada(piadaDemo)
	const x0, x1, y0, y1 = 80.0, 760.0, 90.0, 340.0
	tempoMax := a.Curva[len(a.Curva)-1].Segundo
	px := func(seg float64) float64 { return x0 + (x1-x0)*seg/tempoMax }
	py := func(t float64) float64 { return y1 - (y1-y0)*t }

	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#241210"/>` + "\n")
	// Parede de tijolos discreta ao fundo.
	for linha := 0; linha < 13; linha++ {
		y := linha * 36
		desloc := 0
		if linha%2 == 1 {
			desloc = -48
		}
		for x := desloc; x < 820; x += 96 {
			cor := "#331a14"
			if (linha+x/96)%3 == 0 {
				cor = "#3d2019"
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="90" height="30" rx="3" fill="%s"/>`+"\n", x+3, y+3, cor)
		}
	}
	// Cone do foco de luz.
	b.WriteString(`<polygon points="420,0 190,360 650,360" fill="#ffe9b8" opacity="0.10"/>` + "\n")
	b.WriteString(`<text x="80" y="56" font-family="Georgia,serif" font-size="25" fill="#f3e5c3">Curva de timing da piada — ARA 824 · Humor &amp; Memes</text>` + "\n")
	fmt.Fprintf(&b, `<text x="80" y="80" font-family="Georgia,serif" font-size="14" font-style="italic" fill="#d8b48f">%d palavras · entrega de %s s · nota %d/100 (%s)</text>`+"\n",
		a.Palavras, fmtBR(a.TempoSegundos, 1), a.Nota, escaparXML(a.Veredito))
	for _, t := range []float64{0, 0.5, 1.0} {
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#6e4536" stroke-width="1"/>`+"\n", x0, py(t), x1, py(t))
		fmt.Fprintf(&b, `<text x="%.0f" y="%.1f" font-family="Georgia,serif" font-size="13" fill="#d8b48f" text-anchor="end">%s</text>`+"\n", x0-8, py(t)+4, fmtBR(t, 1))
	}
	pontos := make([]string, len(a.Curva))
	for i, p := range a.Curva {
		pontos[i] = fmt.Sprintf("%.1f,%.1f", px(p.Segundo), py(p.Tensao))
	}
	fmt.Fprintf(&b, `<polygon points="%.1f,%.1f %s %.1f,%.1f" fill="#ffb347" opacity="0.18"/>`+"\n",
		px(a.Curva[0].Segundo), y1, strings.Join(pontos, " "), px(tempoMax), y1)
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#ffb347" stroke-width="3.5" stroke-linejoin="round"/>`+"\n", strings.Join(pontos, " "))
	for _, p := range a.Curva {
		cor := "#f3e5c3"
		if p.Rotulo == "punchline" {
			cor = "#ff5a47"
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="7" fill="%s" stroke="#241210" stroke-width="3"/>`+"\n", px(p.Segundo), py(p.Tensao), cor)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="Georgia,serif" font-size="14" fill="#f3e5c3" text-anchor="middle">%s</text>`+"\n", px(p.Segundo), py(p.Tensao)-15, fmtBR(p.Tensao, 2))
		fmt.Fprintf(&b, `<text x="%.1f" y="372" font-family="Georgia,serif" font-size="14" fill="#f3e5c3" text-anchor="middle">%s</text>`+"\n", px(p.Segundo), escaparXML(p.Rotulo))
		fmt.Fprintf(&b, `<text x="%.1f" y="392" font-family="Georgia,serif" font-size="12" fill="#d8b48f" text-anchor="middle">%s s</text>`+"\n", px(p.Segundo), fmtBR(p.Segundo, 1))
	}
	b.WriteString(`<text x="80" y="432" font-family="Georgia,serif" font-size="13" fill="#d8b48f">A tensão sobe no setup, segura na pausa, estoura na punchline e desce no riso. Gerado pelo próprio código.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
