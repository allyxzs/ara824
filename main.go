package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 824 — Humor & Memes
Formatos cômicos com timing e contexto, 100% local: memes em SVG,
análise de piada, estruturas cômicas e calendário de postagem.

Uso:
  ara824 demo                     meme + piada + estrutura + calendário (fixo)
  ara824 meme "topo" "base" [arquivo] [--formato impacto|comparacao|legenda]
                                  gera o meme em SVG (padrão: meme.svg)
  ara824 piada ["texto"]          analisa setup/punchline/timing (sem texto: a da demo)
  ara824 estrutura [seed]         sorteia uma estrutura cômica do banco
  ara824 calendario [seed]        calendário semanal de postagem
  ara824 grafico [arquivo]        curva de timing da piada demo em SVG
                                  (padrão: assets/grafico.svg)
  ara824 serve [porta]            palco de stand-up em http://127.0.0.1:8240
  ara824 --version                mostra a versão
  ara824 --help                   esta ajuda

Exemplos:
  ara824 meme "Eu disse que ia dormir cedo" "Só mais um episódio"
  ara824 meme "Plano A" "Plano B" comparacao.svg --formato comparacao
  ara824 piada "Comprei caderno, caneta e coragem. A fatura venceu."

Nada sai da sua máquina: o servidor escuta só em 127.0.0.1 e não há
rede, contas nem telemetria. Só a biblioteca padrão do Go.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 824 — Humor & Memes %s\n", versao)
	case "demo":
		fmt.Print(relatorioDemo())
	case "meme":
		if err := comandoMeme(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
	case "piada":
		texto := piadaDemo
		if len(args) > 1 {
			texto = strings.Join(args[1:], " ")
		}
		if err := comandoPiada(texto, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(2)
		}
	case "estrutura":
		e := escolherEstrutura(sementeArg(args[1:]))
		fmt.Printf("Estrutura: %s\n  molde: %s\n  exemplo: %s\n  quando usar: %s\n",
			e.Nome, e.Molde, e.Exemplo, e.Quando)
	case "calendario":
		for _, dia := range calendarioPostagem(sementeArg(args[1:])) {
			fmt.Printf("%-8s %s · %-11s · %s\n", dia.Dia, dia.Horario, dia.Formato, dia.Tema)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func sementeArg(args []string) uint64 {
	if len(args) > 0 {
		if v, err := strconv.ParseUint(args[0], 10, 64); err == nil {
			return v
		}
	}
	return sementeDemo
}

func comandoMeme(args []string) error {
	formato := "impacto"
	var posicionais []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--formato" {
			if i+1 >= len(args) {
				return fmt.Errorf("--formato pede impacto, comparacao ou legenda")
			}
			formato = args[i+1]
			i++
		} else {
			posicionais = append(posicionais, args[i])
		}
	}
	if len(posicionais) < 2 {
		return fmt.Errorf(`uso: ara824 meme "texto de cima" "texto de baixo" [arquivo] [--formato impacto|comparacao|legenda]`)
	}
	destino := "meme.svg"
	if len(posicionais) > 2 {
		destino = posicionais[2]
	}
	svg, ajTopo, ajBase, err := memeSVG(formato, posicionais[0], posicionais[1])
	if err != nil {
		return err
	}
	if err := os.WriteFile(destino, []byte(svg), 0o644); err != nil {
		return err
	}
	fmt.Printf("meme %s gravado em %s (%d bytes)\n", formato, destino, len(svg))
	fmt.Printf("  topo: corpo %.0f, %d linha(s): %s\n", ajTopo.Corpo, len(ajTopo.Linhas), strings.Join(ajTopo.Linhas, " / "))
	fmt.Printf("  base: corpo %.0f, %d linha(s): %s\n", ajBase.Corpo, len(ajBase.Linhas), strings.Join(ajBase.Linhas, " / "))
	return nil
}

func comandoPiada(texto string, saida io.Writer) error {
	a, err := analisarPiada(texto)
	if err != nil {
		return err
	}
	fmt.Fprintf(saida, "Piada: %s\n", a.Texto)
	fmt.Fprintf(saida, "  setup (%d palavras): %s\n", a.PalavrasSetup, a.Setup)
	fmt.Fprintf(saida, "  punchline (%d palavras, %s%% do total): %s\n",
		a.PalavrasPunchline, fmtBR(a.ProporcaoPunch*100, 0), a.Punchline)
	if a.RegraDeTres {
		fmt.Fprintf(saida, "  regra de três: sim — %s\n", strings.Join(a.ItensRegraDeTres, " · "))
	} else {
		fmt.Fprintln(saida, "  regra de três: não")
	}
	fmt.Fprintf(saida, "  %d palavras em %d frases, %d pausa(s), entrega estimada em %s s\n",
		a.Palavras, a.Frases, a.Pausas, fmtBR(a.TempoSegundos, 1))
	fmt.Fprintf(saida, "  nota %d/100 — %s\n", a.Nota, a.Veredito)
	for _, d := range a.Dicas {
		fmt.Fprintf(saida, "  dica: %s\n", d)
	}
	return nil
}
