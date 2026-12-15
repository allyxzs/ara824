# Changelog — ARA 824 — Humor & Memes

## 1.0.0 — 2026-12-15

- Primeira versão: formatos cômicos com timing e contexto, 100%
  local, em Go (só biblioteca padrão).
- Memes em SVG 820×460 em três formatos — impacto (topo/base sobre
  pôr do sol), comparação (plano A × plano B) e legenda (faixa sobre
  o palco) — com texto de impacto de contorno grosso e ajuste
  automático de corpo de fonte e quebra de linhas.
- Analisador de piada: setup × punchline (última frase), proporção da
  punchline, detecção da regra de três com os itens, pergunta no
  setup, pausas, tempo de entrega estimado (~150 ppm + pausas), nota
  0–100 com componentes transparentes, dicas e curva de timing.
- Banco de oito estruturas cômicas com molde, exemplo e quando usar,
  sorteável por semente determinística.
- Calendário semanal de postagem (dia, horário, formato, tema)
  gerado a partir da semente.
- CLI: `demo` determinística, `meme "topo" "base" [arquivo]
  [--formato ...]`, `piada ["texto"]`, `estrutura [seed]`,
  `calendario [seed]`, `grafico`, `serve`, `--version`, `--help`.
- Palco de stand-up em `127.0.0.1:8240`: parede de tijolos, cone de
  luz, banquinho e microfone; gerador de meme com prévia e download
  do SVG, analisador com nota e curva de timing, estruturas e
  calendário — tudo pela API local, sem CDN.
- API JSON local: `/api/health`, `/api/demo`, `POST /api/meme`,
  `POST /api/piada`, `/api/estrutura`, `/api/calendario`.
- `assets/grafico.svg` (curva de timing) gerado pelo próprio código e
  conferido byte a byte no CI; `demo.gif`/`print.png` (820×460)
  gerados com PIL a partir da saída real da demo
  (`tools/make_assets.py`).
