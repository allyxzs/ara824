package main

// Núcleo do ARA 824 — Humor & Memes: formatos cômicos em SVG com
// ajuste automático de fonte/quebra, analisador de piada (setup,
// punchline, regra de três, timing de entrega), banco de estruturas
// cômicas com semente e calendário de postagem. Só stdlib, sem rede.

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// ---------- ajuste de texto (fonte e quebra) ----------

// larguraEstimada estima a largura de um texto em caixa alta negrito
// (fonte de impacto): ~0,60 do corpo por caractere, espaço mais estreito.
func larguraEstimada(texto string, corpo float64) float64 {
	largura := 0.0
	for _, r := range texto {
		if r == ' ' {
			largura += 0.32 * corpo
		} else {
			largura += 0.60 * corpo
		}
	}
	return largura
}

// quebrarTexto quebra em linhas que cabem na largura, palavra a palavra.
func quebrarTexto(texto string, corpo, larguraMax float64) []string {
	palavras := strings.Fields(strings.ToUpper(texto))
	if len(palavras) == 0 {
		return nil
	}
	var linhas []string
	atual := palavras[0]
	for _, p := range palavras[1:] {
		if larguraEstimada(atual+" "+p, corpo) <= larguraMax {
			atual += " " + p
		} else {
			linhas = append(linhas, atual)
			atual = p
		}
	}
	return append(linhas, atual)
}

// Ajuste é o resultado do ajuste automático de um texto de meme.
type Ajuste struct {
	Corpo  float64  `json:"corpo"`
	Linhas []string `json:"linhas"`
}

// ajustarTexto procura o maior corpo (de 64 até 18) em que o texto
// cabe em no máximo maxLinhas linhas dentro da largura.
func ajustarTexto(texto string, larguraMax float64, maxLinhas int) Ajuste {
	for corpo := 64.0; corpo >= 18; corpo -= 2 {
		linhas := quebrarTexto(texto, corpo, larguraMax)
		// Palavra única mais larga que a caixa também reprova o corpo.
		cabe := len(linhas) <= maxLinhas
		for _, l := range linhas {
			if larguraEstimada(l, corpo) > larguraMax {
				cabe = false
			}
		}
		if cabe {
			return Ajuste{Corpo: corpo, Linhas: linhas}
		}
	}
	return Ajuste{Corpo: 18, Linhas: quebrarTexto(texto, 18, larguraMax)}
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// textoImpacto desenha linhas em caixa alta branca com contorno preto
// grosso (paint-order), o clássico texto de meme.
func textoImpacto(linhas []string, corpo, centroX, yBase float64, ancora string) string {
	var b strings.Builder
	alturaLinha := corpo * 1.08
	y := yBase
	if ancora == "topo" {
		y = yBase + corpo*0.85
	}
	for _, linha := range linhas {
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Impact, 'Arial Black', sans-serif" font-size="%.0f" font-weight="900" letter-spacing="1" fill="#ffffff" stroke="#000000" stroke-width="%.1f" paint-order="stroke" stroke-linejoin="round">%s</text>`+"\n",
			centroX, y, corpo, math.Max(4, corpo/9), escaparXML(linha))
		y += alturaLinha
	}
	return b.String()
}

// ---------- formatos de meme em SVG ----------

// Formatos suportados: "impacto" (topo/base), "comparacao" (grade de
// dois painéis) e "legenda" (faixa inferior sobre a cena).
func memeSVG(formato, topo, base string) (string, Ajuste, Ajuste, error) {
	switch formato {
	case "impacto":
		ajTopo := ajustarTexto(topo, 760, 3)
		ajBase := ajustarTexto(base, 760, 3)
		svg := cabecalhoSVG() + cenaPorDoSol() +
			textoImpacto(ajTopo.Linhas, ajTopo.Corpo, 410, 26, "topo") +
			textoImpacto(ajBase.Linhas, ajBase.Corpo, 410, 460-26-float64(len(ajBase.Linhas)-1)*ajBase.Corpo*1.08-ajBase.Corpo*0.2, "base") +
			"</svg>\n"
		return svg, ajTopo, ajBase, nil
	case "comparacao":
		ajTopo := ajustarTexto(topo, 350, 4)
		ajBase := ajustarTexto(base, 350, 4)
		svg := cabecalhoSVG() + cenaComparacao() +
			textoImpacto(ajTopo.Linhas, ajTopo.Corpo, 205, 300, "topo") +
			textoImpacto(ajBase.Linhas, ajBase.Corpo, 615, 300, "topo") +
			"</svg>\n"
		return svg, ajTopo, ajBase, nil
	case "legenda":
		ajBase := ajustarTexto(base, 760, 2)
		ajTopo := ajustarTexto(topo, 760, 1)
		var b strings.Builder
		b.WriteString(cabecalhoSVG())
		b.WriteString(cenaPalco())
		if strings.TrimSpace(topo) != "" {
			b.WriteString(textoImpacto(ajTopo.Linhas, math.Min(ajTopo.Corpo, 40), 410, 22, "topo"))
		}
		b.WriteString(`<rect x="0" y="372" width="820" height="88" fill="#000000" opacity="0.82"/>` + "\n")
		b.WriteString(textoImpacto(ajBase.Linhas, math.Min(ajBase.Corpo, 44), 410, 388, "topo"))
		b.WriteString("</svg>\n")
		return b.String(), ajTopo, ajBase, nil
	default:
		return "", Ajuste{}, Ajuste{}, fmt.Errorf("formato desconhecido: %s (use impacto, comparacao ou legenda)", formato)
	}
}

func cabecalhoSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n"
}

// Cena desenhada à mão: pôr do sol com montanhas (fundo do impacto).
func cenaPorDoSol() string {
	return `<defs><linearGradient id="ceu" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#2b1055"/><stop offset="0.55" stop-color="#7597de"/>
<stop offset="0.8" stop-color="#ff9a5a"/><stop offset="1" stop-color="#ffd194"/>
</linearGradient></defs>
<rect width="820" height="460" fill="url(#ceu)"/>
<circle cx="410" cy="300" r="86" fill="#ffe9b8"/>
<polygon points="0,460 180,300 330,460" fill="#3a2a5e"/>
<polygon points="240,460 470,270 680,460" fill="#2b1d47"/>
<polygon points="560,460 730,330 820,400 820,460" fill="#1d1433"/>
<rect y="428" width="820" height="32" fill="#140d24"/>
`
}

// Dois painéis: o plano A (careta) e o plano B (sorriso).
func cenaComparacao() string {
	var b strings.Builder
	b.WriteString(`<rect width="820" height="460" fill="#191024"/>` + "\n")
	b.WriteString(`<rect x="16" y="16" width="378" height="268" rx="12" fill="#4a355e"/>` + "\n")
	b.WriteString(`<rect x="426" y="16" width="378" height="268" rx="12" fill="#7a4a21"/>` + "\n")
	// Rosto contrariado (esquerda) e rosto contente (direita).
	b.WriteString(`<circle cx="205" cy="140" r="72" fill="#e8c39a"/>` + "\n")
	b.WriteString(`<circle cx="178" cy="122" r="8" fill="#241b33"/><circle cx="232" cy="122" r="8" fill="#241b33"/>` + "\n")
	b.WriteString(`<path d="M168 190 q37 -26 74 0" fill="none" stroke="#241b33" stroke-width="7" stroke-linecap="round"/>` + "\n")
	b.WriteString(`<path d="M160 100 l34 12 M250 100 l-34 12" stroke="#241b33" stroke-width="7" stroke-linecap="round"/>` + "\n")
	b.WriteString(`<circle cx="615" cy="140" r="72" fill="#f2cf9f"/>` + "\n")
	b.WriteString(`<circle cx="588" cy="122" r="8" fill="#241b33"/><circle cx="642" cy="122" r="8" fill="#241b33"/>` + "\n")
	b.WriteString(`<path d="M572 168 q43 42 86 0" fill="none" stroke="#241b33" stroke-width="7" stroke-linecap="round"/>` + "\n")
	b.WriteString(`<text x="205" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="21" fill="#f3e5c3">PLANO A</text>` + "\n")
	b.WriteString(`<text x="615" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="21" fill="#f3e5c3">PLANO B</text>` + "\n")
	return b.String()
}

// Parede de tijolos com foco de luz (fundo da legenda).
func cenaPalco() string {
	var b strings.Builder
	b.WriteString(`<rect width="820" height="460" fill="#3d1d16"/>` + "\n")
	for linha := 0; linha < 12; linha++ {
		y := linha * 34
		desloc := 0
		if linha%2 == 1 {
			desloc = -45
		}
		for x := desloc; x < 820; x += 90 {
			cor := "#6e3423"
			if (linha+x/90)%3 == 0 {
				cor = "#7d3d28"
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="84" height="28" rx="3" fill="%s"/>`+"\n", x+3, y+3, cor)
		}
	}
	b.WriteString(`<polygon points="410,0 250,372 570,372" fill="#ffe9b8" opacity="0.20"/>` + "\n")
	b.WriteString(`<ellipse cx="410" cy="372" rx="180" ry="20" fill="#ffe9b8" opacity="0.25"/>` + "\n")
	// Banquinho e microfone.
	b.WriteString(`<rect x="330" y="300" width="86" height="12" rx="5" fill="#2a1a10"/>` + "\n")
	b.WriteString(`<path d="M342 312 l-8 60 M404 312 l8 60 M373 312 v60" stroke="#2a1a10" stroke-width="7"/>` + "\n")
	b.WriteString(`<path d="M486 372 L462 238" stroke="#14100c" stroke-width="7"/>` + "\n")
	b.WriteString(`<circle cx="458" cy="224" r="19" fill="#241b33"/><circle cx="458" cy="224" r="19" fill="none" stroke="#8d7cb3" stroke-width="3"/>` + "\n")
	return b.String()
}

// ---------- analisador de piada ----------

// PontoTiming é um ponto da curva de tensão/riso da entrega.
type PontoTiming struct {
	Rotulo  string  `json:"rotulo"`
	Segundo float64 `json:"segundo"`
	Tensao  float64 `json:"tensao"`
}

// AnalisePiada é o parecer completo sobre uma piada escrita.
type AnalisePiada struct {
	Texto             string        `json:"texto"`
	Palavras          int           `json:"palavras"`
	Frases            int           `json:"frases"`
	Setup             string        `json:"setup"`
	Punchline         string        `json:"punchline"`
	PalavrasSetup     int           `json:"palavras_setup"`
	PalavrasPunchline int           `json:"palavras_punchline"`
	ProporcaoPunch    float64       `json:"proporcao_punchline"`
	RegraDeTres       bool          `json:"regra_de_tres"`
	ItensRegraDeTres  []string      `json:"itens_regra_de_tres,omitempty"`
	PerguntaNoSetup   bool          `json:"pergunta_no_setup"`
	Pausas            int           `json:"pausas"`
	TempoSegundos     float64       `json:"tempo_segundos"`
	Nota              int           `json:"nota"`
	Veredito          string        `json:"veredito"`
	Dicas             []string      `json:"dicas"`
	Curva             []PontoTiming `json:"curva_timing"`
}

func dividirFrases(texto string) []string {
	var frases []string
	var atual strings.Builder
	runas := []rune(texto)
	for i, r := range runas {
		atual.WriteRune(r)
		if (r == '.' || r == '!' || r == '?') && (i+1 == len(runas) || unicode.IsSpace(runas[i+1])) {
			if f := strings.TrimSpace(atual.String()); f != "" {
				frases = append(frases, f)
			}
			atual.Reset()
		}
	}
	if f := strings.TrimSpace(atual.String()); f != "" {
		frases = append(frases, f)
	}
	return frases
}

func contarPalavras(s string) int { return len(strings.Fields(s)) }

// detectarRegraDeTres procura o padrão "X, Y e Z" numa frase.
func detectarRegraDeTres(frases []string) (bool, []string) {
	for _, frase := range frases {
		partes := strings.Split(frase, ",")
		if len(partes) < 2 {
			continue
		}
		ultima := strings.TrimSpace(partes[len(partes)-1])
		if idx := strings.LastIndex(ultima, " e "); idx > 0 {
			// "X, Y e Z": o item do meio é o trecho antes do último
			// " e "; com mais vírgulas, os itens são os três finais.
			itens := []string{
				strings.TrimSpace(partes[len(partes)-2]),
				strings.TrimSpace(ultima[:idx]),
				strings.TrimSpace(strings.TrimRight(ultima[idx+3:], ".!?")),
			}
			if itens[0] != "" && itens[1] != "" && itens[2] != "" {
				return true, itens
			}
		}
	}
	return false, nil
}

// analisarPiada mede estrutura e timing: setup é tudo antes da última
// frase; punchline é a última frase. Entrega a ~150 palavras/minuto,
// com pausas de 0,35 s por vírgula, 0,8 s por reticências e 0,6 s de
// respiro antes da punchline.
func analisarPiada(texto string) (AnalisePiada, error) {
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return AnalisePiada{}, fmt.Errorf("piada vazia: escreva o setup e a punchline")
	}
	frases := dividirFrases(texto)
	punch := frases[len(frases)-1]
	setup := strings.Join(frases[:len(frases)-1], " ")
	palavras := contarPalavras(texto)
	palavrasPunch := contarPalavras(punch)
	palavrasSetup := palavras - palavrasPunch
	virgulas := strings.Count(texto, ",")
	reticencias := strings.Count(texto, "...") + strings.Count(texto, "…")
	pausas := virgulas + reticencias
	tempo := float64(palavras)/2.5 + float64(virgulas)*0.35 + float64(reticencias)*0.8
	if len(frases) > 1 {
		tempo += 0.6 // respiro antes da punchline
	}
	regra, itens := detectarRegraDeTres(frases)
	pergunta := strings.Contains(setup, "?")
	proporcao := 0.0
	if palavras > 0 {
		proporcao = float64(palavrasPunch) / float64(palavras)
	}

	// Nota 0–100, componentes transparentes.
	nota := 0
	var dicas []string
	if len(frases) >= 2 {
		nota += 20
	} else {
		dicas = append(dicas, "separe setup e punchline em frases: a última frase é a virada")
	}
	if proporcao > 0 && proporcao <= 0.40 {
		nota += 25
	} else if proporcao <= 0.55 {
		nota += 12
		dicas = append(dicas, "encurte a punchline: ela rende mais com até 40% das palavras")
	} else if len(frases) >= 2 {
		dicas = append(dicas, "a punchline está longa demais em relação ao setup; corte sem dó")
	}
	if regra {
		nota += 20
	} else {
		dicas = append(dicas, "experimente a regra de três no setup: dois itens normais e o terceiro quebra o padrão")
	}
	if pergunta {
		nota += 10
	}
	if tempo >= 4 && tempo <= 25 {
		nota += 15
	} else if tempo > 25 {
		dicas = append(dicas, "para palco, mire 4–25 s de entrega; acima disso o público dispersa")
	} else {
		dicas = append(dicas, "piada muito curta: dê um respiro de setup antes da virada")
	}
	if pausas >= 1 && pausas <= 6 {
		nota += 10
	} else if pausas > 6 {
		dicas = append(dicas, "pausas demais quebram o ritmo; guarde o silêncio para antes da punchline")
	}
	if nota > 100 {
		nota = 100
	}
	veredito := "precisa de ensaio"
	switch {
	case nota >= 85:
		veredito = "pronta para o palco"
	case nota >= 65:
		veredito = "funciona; lapide o timing"
	case nota >= 45:
		veredito = "tem graça escondida"
	}
	if len(dicas) == 0 {
		dicas = append(dicas, "estrutura redonda: ensaie a pausa antes da punchline e grave a reação")
	}

	// Curva de timing: a tensão sobe frase a frase no setup, segura no
	// respiro, estoura na punchline e desce no riso.
	var curva []PontoTiming
	segundo := 0.0
	curva = append(curva, PontoTiming{"início", 0, 0.10})
	frasesSetup := frases[:len(frases)-1]
	for i, f := range frasesSetup {
		segundo += float64(contarPalavras(f))/2.5 + float64(strings.Count(f, ","))*0.35
		tensao := 0.35 + 0.5*float64(i+1)/float64(max(1, len(frasesSetup)))
		curva = append(curva, PontoTiming{fmt.Sprintf("setup %d", i+1), arredondar1(segundo), arredondar2(tensao)})
	}
	if len(frases) > 1 {
		segundo += 0.6
		curva = append(curva, PontoTiming{"pausa", arredondar1(segundo), 0.90})
	}
	segundo += float64(palavrasPunch) / 2.5
	curva = append(curva, PontoTiming{"punchline", arredondar1(segundo), 1.0})
	curva = append(curva, PontoTiming{"riso", arredondar1(segundo + 1.2), 0.45})

	return AnalisePiada{
		Texto: texto, Palavras: palavras, Frases: len(frases),
		Setup: setup, Punchline: punch,
		PalavrasSetup: palavrasSetup, PalavrasPunchline: palavrasPunch,
		ProporcaoPunch: arredondar2(proporcao),
		RegraDeTres:    regra, ItensRegraDeTres: itens,
		PerguntaNoSetup: pergunta, Pausas: pausas,
		TempoSegundos: arredondar1(tempo), Nota: nota, Veredito: veredito,
		Dicas: dicas, Curva: curva,
	}, nil
}

func arredondar1(v float64) float64 { return math.Round(v*10) / 10 }
func arredondar2(v float64) float64 { return math.Round(v*100) / 100 }

// fmtBR formata com vírgula decimal (pt-BR).
func fmtBR(v float64, casas int) string {
	return strings.Replace(fmt.Sprintf("%.*f", casas, v), ".", ",", 1)
}

// ---------- banco de estruturas cômicas ----------

// Estrutura é um molde cômico reutilizável.
type Estrutura struct {
	Nome    string `json:"nome"`
	Molde   string `json:"molde"`
	Exemplo string `json:"exemplo"`
	Quando  string `json:"quando_usar"`
}

var estruturas = []Estrutura{
	{"Regra de três", "Dois itens normais e o terceiro quebra o padrão: “trouxe café, bolo e um plano de fuga”.", "Comprei caderno, caneta e coragem para abrir a fatura.", "listas, enumerações e setups de palco"},
	{"Callback", "Plante um detalhe bobo no começo e traga de volta no fim, mudado.", "“…e foi assim que o guarda-chuva de bolinhas virou meu advogado.”", "textos longos, vídeos e séries de posts"},
	{"Exagero progressivo", "Cada frase aumenta a aposta até o absurdo.", "Estava tão quente que o ventilador pediu férias.", "reclamações do cotidiano e calor/fila/trânsito"},
	{"Inversão de expectativa", "Setup promete A; a punchline entrega o oposto com cara séria.", "Fui ao médico por causa da memória. Ele mandou eu voltar amanhã para lembrar o diagnóstico.", "piadas curtas e legendas"},
	{"Personificação", "Dê vontade e opinião a um objeto ou aplicativo.", "Meu despertador e eu temos uma relação tóxica: ele grita, eu ignoro.", "tecnologia, casa e trabalho"},
	{"Autodepreciação leve", "O alvo é você mesmo, sem crueldade: o público ri junto.", "Minha vida fitness é tão ativa que o relógio me pergunta se estou bem.", "stand-up e redes sociais"},
	{"Pergunta e resposta torta", "Pergunta inocente, resposta literal demais.", "— Você tem horas? — Tenho, mas estão todas ocupadas.", "diálogos, esquetes e memes de conversa"},
	{"Comparação doméstica", "Compare o grandioso com algo da cozinha ou do bairro.", "Reunião de segunda é igual a micro-ondas: todo mundo olha, ninguém sabe o que está acontecendo lá dentro.", "trabalho, família e vizinhança"},
}

// escolherEstrutura sorteia uma estrutura pela semente (xorshift64*):
// mesma semente, mesma estrutura, em qualquer máquina.
func escolherEstrutura(semente uint64) Estrutura {
	x := semente ^ 0xA824_5EED_0000_0001
	if x == 0 {
		x = 0x9E37_79B9_7F4A_7C15
	}
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	x *= 0x2545_F491_4F6C_DD1D
	return estruturas[x%uint64(len(estruturas))]
}

// ---------- calendário de postagem ----------

// DiaPostagem é um dia do calendário semanal de humor.
type DiaPostagem struct {
	Dia     string `json:"dia"`
	Formato string `json:"formato"`
	Horario string `json:"horario"`
	Tema    string `json:"tema"`
}

var diasSemana = []string{"segunda", "terça", "quarta", "quinta", "sexta", "sábado", "domingo"}
var formatosCalendario = []string{"impacto", "comparacao", "legenda", "piada curta", "impacto", "comparacao", "legenda"}
var horariosCalendario = []string{"12h15", "19h30", "12h15", "20h00", "18h45", "11h00", "19h00"}
var temasCalendario = []string{
	"segunda-feira e café", "trabalho e reuniões", "celular e bateria",
	"academia e sofá", "sextou (ou quase)", "família no almoço", "domingo à noite e a segunda chegando",
	"chuva e guarda-chuva esquecido", "fila do mercado", "Wi-Fi que cai na melhor parte",
}

// calendarioPostagem monta a semana a partir da semente: os temas
// giram, formatos e horários seguem o ritmo da semana.
func calendarioPostagem(semente uint64) []DiaPostagem {
	desloc := int((semente + 6) % uint64(len(temasCalendario))) // semente 824 alinha segunda com café
	semana := make([]DiaPostagem, 7)
	for i := 0; i < 7; i++ {
		semana[i] = DiaPostagem{
			Dia:     diasSemana[i],
			Formato: formatosCalendario[i],
			Horario: horariosCalendario[i],
			Tema:    temasCalendario[(desloc+i)%len(temasCalendario)],
		}
	}
	return semana
}
