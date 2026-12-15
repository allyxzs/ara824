<p align="center">
  <img src="assets/logo.svg" width="120" alt="Logo do ARA 824 — Humor & Memes: parede de tijolos, foco de luz, banquinho e microfone de stand-up">
</p>

# ARA 824 — Humor & Memes

> **A graça está no timing — e o timing, aqui, é medido.**

![Demonstração do ARA 824 — Humor & Memes: o foco balança no palco de tijolos, o medidor de risos sobe e a punchline aparece](assets/demo.gif)

`Go (só stdlib)` · `100% local e privado` · `127.0.0.1:8240` · `sem dependências` · `MIT`

Formatos cômicos com timing e contexto, inteiros na sua máquina:
**memes em SVG** em três formatos com **ajuste automático de fonte e
quebra**, um **analisador de piada** que separa setup e punchline,
detecta a **regra de três** e estima o **tempo de entrega**, um **banco
de estruturas cômicas** sorteável por semente e um **calendário semanal
de postagem**. Sem nuvem, sem conta, sem telemetria — é o agente **824**
da família ARA, na família 8xx de criação e mídia.

![Print do palco de stand-up do ARA 824 com o meme da demo, a nota 90/100 e o medidor de risos](assets/print.png)

![Gráfico SVG da curva de timing da piada de demonstração: tensão do setup, pausa, punchline e riso](assets/grafico.svg)

## Os formatos de meme

| Formato | Como é | Comando |
|---|---|---|
| `impacto` | texto no topo e na base sobre um pôr do sol desenhado em SVG, caixa alta branca com contorno preto grosso | `ara824 meme "topo" "base"` |
| `comparacao` | grade de dois painéis — plano A (careta) × plano B (sorriso) — com legenda em cada um | `--formato comparacao` |
| `legenda` | faixa preta inferior sobre o palco de tijolos, com banquinho e microfone | `--formato legenda` |

O ajuste é automático: o gerador procura o maior corpo de fonte (de 64
até 18) em que o texto cabe na largura em até 3 linhas, quebrando
palavra a palavra com largura estimada de fonte de impacto. Texto
curto sai grande; texto longo encolhe e quebra sozinho — e o comando
conta o que fez.

## Demonstração (valores reais)

`./bin/ara824 demo` é fixa e determinística — os mesmos valores em
qualquer máquina ou clone:

```text
Meme de impacto (SVG 820×460):
  topo: "Eu disse que ia dormir cedo" → corpo 64, 2 linha(s): EU DISSE QUE IA / DORMIR CEDO
  base: "Só mais um episódio (eram 3h da manhã)" → corpo 64, 2 linha(s): SÓ MAIS UM EPISÓDIO / (ERAM 3H DA MANHÃ)

Piada analisada:
  Eu entrei na academia, comprei tênis novo e baixei três aplicativos de treino. O sofá baixou um: me chamar pelo nome.
  setup (13 palavras): Eu entrei na academia, comprei tênis novo e baixei três aplicativos de treino.
  punchline (8 palavras, 38% do total): O sofá baixou um: me chamar pelo nome.
  regra de três: sim — Eu entrei na academia · comprei tênis novo · baixei três aplicativos de treino
  21 palavras em 2 frases, 1 pausa(s), entrega estimada em 9,4 s
  nota 90/100 — pronta para o palco
  curva de timing: início 0,0 s (0,10) → setup 1 5,6 s (0,85) → pausa 6,1 s (0,90) → punchline 9,4 s (1,00) → riso 10,5 s (0,45)
```

A estrutura sorteada pela semente 824 é **Exagero progressivo**
(“Estava tão quente que o ventilador pediu férias”), e o calendário da
semana sai alinhado com o ritmo dos dias:

| Dia | Hora | Formato | Tema |
|---|---|---|---|
| segunda | 12h15 | impacto | segunda-feira e café |
| terça | 19h30 | comparacao | trabalho e reuniões |
| quarta | 12h15 | legenda | celular e bateria |
| quinta | 20h00 | piada curta | academia e sofá |
| sexta | 18h45 | impacto | sextou (ou quase) |
| sábado | 11h00 | comparacao | família no almoço |
| domingo | 19h00 | legenda | domingo à noite e a segunda chegando |

## Como a piada é analisada

- **Setup × punchline**: a última frase é a punchline; tudo antes é
  setup. A proporção ideal da punchline é até 40% das palavras.
- **Regra de três**: o padrão “X, Y e Z” é detectado e os três itens
  são listados.
- **Timing de entrega**: ~150 palavras por minuto, mais 0,35 s por
  vírgula, 0,8 s por reticências e 0,6 s de respiro antes da
  punchline. Para palco, o alvo é entregar em 4–25 s.
- **Nota 0–100** com componentes transparentes: estrutura em frases
  (20), punchline enxuta (25), regra de três (20), pergunta no setup
  (10), tempo no alvo (15) e pausas na medida (10) — sempre com dicas
  do que lapidar.
- **Curva de timing**: a tensão sobe frase a frase no setup, segura na
  pausa, estoura na punchline (1,00) e desce no riso — é o
  `grafico.svg` acima, gerado pelo próprio código.

O banco tem **oito estruturas** (regra de três, callback, exagero
progressivo, inversão de expectativa, personificação, autodepreciação
leve, pergunta e resposta torta, comparação doméstica), cada uma com
molde, exemplo e quando usar; a semente escolhe de forma
determinística.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara824 demo
./bin/ara824 meme "Eu disse que ia dormir cedo" "Só mais um episódio"
./bin/ara824 meme "Plano A" "Plano B" comparacao.svg --formato comparacao
./bin/ara824 piada "Comprei caderno, caneta e coragem. A fatura venceu."
./bin/ara824 estrutura 824
./bin/ara824 calendario 824
./bin/ara824 grafico assets/grafico.svg
./bin/ara824 serve       # palco em http://127.0.0.1:8240
./bin/ara824 --help
```

## Interface web: o palco de stand-up

`./bin/ara824 serve` abre, só em `127.0.0.1:8240`, o palco: parede de
tijolos, cone de luz, banquinho e microfone. É interativo de verdade —
o **gerador de meme** chama a API local e mostra o SVG com o ajuste de
fonte aplicado (dá para baixar o arquivo), o **analisador de piada**
devolve nota, veredito, dicas e a curva de timing desenhada, o **banco
de estruturas** sorteia pela semente e o **calendário** da semana vem
da demonstração. Nada de CDN ou fonte externa.

## API JSON local

| Rota | O que devolve |
|---|---|
| `GET /api/health` (ou `/api/saude`) | status, agente, versão, porta |
| `GET /api/demo` | meme, análise da piada, estrutura e calendário da demo |
| `POST /api/meme` `{"formato":"impacto","topo":"...","base":"..."}` | SVG do meme + ajustes de fonte |
| `POST /api/piada` `{"texto":"setup. punchline."}` | análise completa com curva de timing |
| `GET /api/estrutura?seed=824` | uma estrutura cômica do banco |
| `GET /api/calendario?seed=824` | o calendário semanal de postagem |

## Testes

```sh
go vet ./... && go test ./... -count=1   # ou: make test
make check                               # testes + grafico.svg byte a byte
```

São **11 testes** cobrindo ajuste de fonte/quebra, os três formatos de
meme (com escape de XML e determinismo), a análise da piada da demo e
casos-limite, estruturas com semente, calendário, demo, gráfico e o
servidor (health, página, meme, piada, estrutura, 404/405/400). O CI
(`.github/workflows/ci.yml`, ubuntu-24.04) roda vet, testes, demo,
comandos de domínio e confere o `grafico.svg` byte a byte.

## Privacidade

Tudo roda na sua máquina: o servidor escuta apenas em `127.0.0.1`, não
há rede externa, conta, telemetria, fonte ou CDN. Seus memes e piadas
não são gravados nem saem do computador.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja `LICENSE`.
