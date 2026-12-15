package main

// Página do palco de stand-up: parede de tijolos, cone de luz,
// banquinho e microfone. Interativa de verdade: o meme é gerado pela
// API local (SVG), a piada é analisada na hora, a estrutura sai do
// banco com semente e o calendário vem da demonstração. Sem CDN.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 824 — Humor &amp; Memes · o palco</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;color:#f7ead2;font-family:Georgia,'Times New Roman',serif;
    background:
      repeating-linear-gradient(0deg,transparent 0 30px,rgba(0,0,0,.45) 30px 34px),
      repeating-linear-gradient(90deg,transparent 0 86px,rgba(0,0,0,.35) 86px 90px),
      linear-gradient(#5a2a1c,#3d1d16);}
  .foco{position:relative;max-width:1020px;margin:0 auto;padding:34px 20px 8px;text-align:center}
  .foco::before{content:"";position:absolute;inset:0 12% auto;height:430px;pointer-events:none;
    background:linear-gradient(rgba(255,233,184,.30),rgba(255,233,184,.04));
    clip-path:polygon(44% 0,56% 0,92% 100%,8% 100%)}
  .letreiro{display:inline-block;border:3px solid #ffb347;border-radius:10px;padding:10px 26px;
    background:rgba(20,10,8,.72);box-shadow:0 0 34px rgba(255,179,71,.45);position:relative}
  h1{margin:0;font-size:34px;letter-spacing:2px}
  h1 .neon{color:#ffb347;text-shadow:0 0 12px rgba(255,179,71,.9)}
  .slogan{font-style:italic;color:#e8c9a0;margin:10px 0 0;position:relative}
  .palco{position:relative;height:190px;max-width:760px;margin:6px auto 0}
  .chao{position:absolute;left:4%;right:4%;bottom:8px;height:26px;border-radius:50%;
    background:radial-gradient(ellipse,rgba(255,233,184,.5),rgba(255,233,184,0) 70%)}
  .banquinho{position:absolute;left:30%;bottom:22px;width:104px}
  .banquinho .assento{height:14px;background:#2a1a10;border-radius:6px;box-shadow:inset 0 3px 0 #4a2f1a}
  .banquinho .pernas{height:74px;background:
    linear-gradient(84deg,transparent 46%,#2a1a10 46% 54%,transparent 54%),
    linear-gradient(96deg,transparent 46%,#2a1a10 46% 54%,transparent 54%)}
  .microfone{position:absolute;left:58%;bottom:22px;width:60px;height:168px}
  .microfone .cabeca{width:40px;height:40px;border-radius:50%;margin:0 auto;
    background:radial-gradient(circle at 35% 30%,#6b5a8a,#241b33 70%);border:3px solid #8d7cb3}
  .microfone .haste{width:6px;height:104px;background:#14100c;margin:-2px auto 0;transform:rotate(7deg);transform-origin:top}
  .microfone .base{width:56px;height:8px;background:#14100c;border-radius:4px;margin:0 auto}
  .risos{position:absolute;right:6%;bottom:64px;font-size:15px;color:#ffd98a;font-style:italic;
    transform:rotate(-4deg)}
  main{max-width:1020px;margin:0 auto;padding:6px 20px 40px;display:grid;gap:22px;
    grid-template-columns:1fr 1fr}
  @media(max-width:820px){main{grid-template-columns:1fr}}
  section{background:rgba(24,12,10,.88);border:1px solid #8a5a3a;border-radius:12px;padding:18px 20px}
  h2{margin:0 0 12px;font-size:20px;color:#ffb347;letter-spacing:1px}
  label{display:block;font-size:13px;color:#e8c9a0;letter-spacing:1px;margin:10px 0 4px}
  input,select,textarea{width:100%;background:#1d0f0c;color:#f7ead2;border:1px solid #8a5a3a;
    border-radius:6px;padding:9px 11px;font-family:inherit;font-size:15px}
  textarea{min-height:92px;resize:vertical}
  button{background:#a63d1f;color:#fff3df;border:2px solid #ffb347;border-radius:999px;
    padding:9px 20px;font-family:inherit;font-size:15px;cursor:pointer;margin-top:14px}
  button:hover{background:#bf4a24}
  button.secundario{background:#33203f}
  .previa{margin-top:14px;border-radius:8px;overflow:hidden;line-height:0}
  .previa svg{width:100%;height:auto}
  .parecer{margin-top:14px;font-size:15px;line-height:1.55}
  .nota{display:inline-block;font-size:30px;color:#ffb347;border:2px solid #ffb347;
    border-radius:50%;width:74px;height:74px;line-height:70px;text-align:center;vertical-align:middle}
  .medidor{height:14px;background:#2a1712;border-radius:7px;overflow:hidden;margin:10px 0 4px}
  .medidor i{display:block;height:100%;background:linear-gradient(90deg,#7d3d28,#ffb347,#ff5a47)}
  .curva{display:flex;align-items:flex-end;gap:6px;height:84px;border-bottom:2px solid #ffb347;margin-top:12px}
  .curva div{flex:1;background:linear-gradient(#ffb347,#a63d1f);border-radius:4px 4px 0 0;position:relative;min-height:4px}
  .curva span{position:absolute;top:-19px;left:50%;transform:translateX(-50%);font-size:11px;white-space:nowrap}
  .rotulos{display:flex;gap:6px}
  .rotulos div{flex:1;text-align:center;font-size:11px;color:#e8c9a0;padding-top:4px}
  ul{margin:8px 0;padding-left:20px;line-height:1.6}
  table{width:100%;border-collapse:collapse;font-size:14px}
  td,th{border-bottom:1px solid #5a3a2a;padding:6px 4px;text-align:left}
  .largo{grid-column:1/-1}
  footer{text-align:center;color:#c9a27a;font-style:italic;font-size:13px;padding:0 16px 30px}
  code{color:#ffd98a}
</style>
</head>
<body>
<div class="foco">
  <div class="letreiro"><h1>ARA 824 · <span class="neon">Humor &amp; Memes</span></h1></div>
  <p class="slogan">formatos cômicos com timing e contexto — o palco é seu, a máquina é sua também</p>
  <div class="palco" aria-hidden="true">
    <div class="chao"></div>
    <div class="banquinho"><div class="assento"></div><div class="pernas"></div></div>
    <div class="microfone"><div class="cabeca"></div><div class="haste"></div><div class="base"></div></div>
    <div class="risos">“ha!” — plateia de uma pessoa só, mas sincera</div>
  </div>
</div>

<main>
  <section>
    <h2>Gerador de meme</h2>
    <label for="formato">Formato</label>
    <select id="formato">
      <option value="impacto">Impacto — texto no topo e na base</option>
      <option value="comparacao">Comparação — plano A × plano B</option>
      <option value="legenda">Legenda — faixa sobre o palco</option>
    </select>
    <label for="topo">Texto de cima / plano A</label>
    <input id="topo" value="Eu disse que ia dormir cedo">
    <label for="base">Texto de baixo / plano B</label>
    <input id="base" value="Só mais um episódio (eram 3h da manhã)">
    <button id="gerar">Gerar o meme</button>
    <button id="baixar" class="secundario">Baixar o SVG</button>
    <div class="previa" id="previa" aria-live="polite"></div>
    <p class="parecer" id="ajuste"></p>
  </section>

  <section>
    <h2>Analisador de piada</h2>
    <label for="piada">Sua piada (setup, depois a punchline na última frase)</label>
    <textarea id="piada">Eu entrei na academia, comprei tênis novo e baixei três aplicativos de treino. O sofá baixou um: me chamar pelo nome.</textarea>
    <button id="analisar">Analisar o timing</button>
    <div class="parecer" id="parecer" aria-live="polite"></div>
    <div class="curva" id="curva"></div>
    <div class="rotulos" id="rotulos"></div>
  </section>

  <section>
    <h2>Banco de estruturas</h2>
    <label for="seed">Semente (mesma semente, mesma estrutura)</label>
    <input id="seed" type="number" value="824">
    <button id="estrutura">Sortear estrutura</button>
    <div class="parecer" id="estrutura-saida" aria-live="polite"></div>
  </section>

  <section>
    <h2>Calendário de postagem</h2>
    <table><thead><tr><th>Dia</th><th>Hora</th><th>Formato</th><th>Tema</th></tr></thead>
    <tbody id="calendario"></tbody></table>
  </section>
</main>

<footer>ARA 824 — Humor &amp; Memes · 100% local em 127.0.0.1:8240 · pela CLI: <code>ara824 meme "topo" "base"</code> · <code>ara824 piada "..."</code></footer>

<script>
"use strict";
const $ = id => document.getElementById(id);
let svgAtual = "";
async function gerarMeme(){
  const r = await fetch("/api/meme", {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({formato:$("formato").value, topo:$("topo").value, base:$("base").value})});
  const d = await r.json();
  if(!r.ok){ $("ajuste").textContent = d.erro || "não deu para gerar"; return; }
  svgAtual = d.svg;
  $("previa").innerHTML = d.svg;
  $("ajuste").textContent = "Ajuste automático: topo em corpo " + d.ajuste_topo.corpo +
    " (" + d.ajuste_topo.linhas.length + " linha(s)), base em corpo " + d.ajuste_base.corpo +
    " (" + d.ajuste_base.linhas.length + " linha(s)).";
}
$("gerar").onclick = gerarMeme;
["formato","topo","base"].forEach(id=>$(id).addEventListener("change", gerarMeme));
$("baixar").onclick = ()=>{
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([svgAtual], {type:"image/svg+xml"}));
  a.download = "meme-ara824.svg"; a.click(); URL.revokeObjectURL(a.href);
};
async function analisar(){
  const r = await fetch("/api/piada", {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify({texto:$("piada").value})});
  const d = await r.json();
  if(!r.ok){ $("parecer").textContent = d.erro || "não deu para analisar"; return; }
  const virgula = v => String(v).replace(".", ",");
  $("parecer").innerHTML =
    '<span class="nota">' + d.nota + '</span> <b>' + d.veredito + "</b><br>" +
    d.palavras + " palavras em " + d.frases + " frases · entrega de " + virgula(d.tempo_segundos) +
    " s · punchline com " + Math.round(d.proporcao_punchline*100) + "% das palavras" +
    (d.regra_de_tres ? " · regra de três detectada (" + d.itens_regra_de_tres.join(" · ") + ")" : "") +
    '<div class="medidor"><i style="width:' + d.nota + '%"></i></div>' +
    "<ul>" + d.dicas.map(x=>"<li>"+x+"</li>").join("") + "</ul>";
  $("curva").innerHTML = d.curva_timing.map(p=>
    '<div style="height:' + Math.round(p.tensao*100) + '%"><span>' + virgula(p.tensao) + "</span></div>").join("");
  $("rotulos").innerHTML = d.curva_timing.map(p=>"<div>" + p.rotulo + "<br>" + virgula(p.segundo) + " s</div>").join("");
}
$("analisar").onclick = analisar;
async function estrutura(){
  const d = await (await fetch("/api/estrutura?seed=" + ($("seed").value||"824"))).json();
  $("estrutura-saida").innerHTML = "<b>" + d.nome + "</b><br>" + d.molde +
    "<br><i>Exemplo:</i> " + d.exemplo + "<br><i>Quando usar:</i> " + d.quando_usar;
}
$("estrutura").onclick = estrutura;
(async function iniciar(){
  const demo = await (await fetch("/api/demo")).json();
  $("calendario").innerHTML = demo.calendario.map(d=>
    "<tr><td>" + d.dia + "</td><td>" + d.horario + "</td><td>" + d.formato + "</td><td>" + d.tema + "</td></tr>").join("");
  await gerarMeme(); await analisar(); await estrutura();
})();
</script>
</body>
</html>
`
