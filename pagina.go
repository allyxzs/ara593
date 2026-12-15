package main

// PaginaHTML: a mesa do leiloeiro — tampo de madeira escura com veios,
// martelo e base de batida, plaqueta numerada que se levanta ao dar lance
// e fichas de lote em papel creme sobre a mesa.
const PaginaHTML = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 593 — Antiguidades &amp; Leilões</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#f3e2c2;
background:repeating-linear-gradient(93deg,#2b1a10 0 46px,#311d11 46px 92px,#26170d 92px 140px)}
header{padding:26px 28px 8px;display:flex;gap:26px;align-items:flex-end;flex-wrap:wrap}
h1{margin:0;font-size:34px;letter-spacing:.5px}
h1 small{display:block;font-size:15px;font-weight:normal;color:#cdb894;margin-top:4px}
.ressalva{margin:10px 28px;padding:10px 14px;border:1px dashed #c9973f;border-radius:4px;
background:rgba(0,0,0,.35);font-size:14px;max-width:900px}
.mesa{display:flex;gap:34px;align-items:flex-end;padding:6px 28px 0}
.base{width:150px;height:22px;border-radius:50%;background:radial-gradient(ellipse at 50% 35%,#8a5a2b,#4a2c12 70%);
box-shadow:0 8px 14px rgba(0,0,0,.55)}
.martelo{transform-origin:88% 88%;transition:transform .18s ease-in}
.martelo.batendo{transform:rotate(-32deg)}
.plaqueta{width:92px;height:118px;background:#f6ecd4;color:#3a2410;border:3px solid #8a5a2b;
border-radius:6px;text-align:center;box-shadow:0 10px 18px rgba(0,0,0,.5);
transform:translateY(26px) rotate(-3deg);transition:transform .25s ease-out}
.plaqueta.levantada{transform:translateY(-34px) rotate(2deg)}
.plaqueta b{display:block;font-size:52px;line-height:1.15}
.plaqueta span{font-size:11px;letter-spacing:2px;text-transform:uppercase}
.cabo{width:10px;height:44px;background:#6b421c;margin:0 auto}
main{display:grid;grid-template-columns:repeat(auto-fit,minmax(290px,1fr));gap:20px;padding:26px 28px 40px}
.lote{background:#f6ecd4;color:#33200e;border-radius:3px;padding:18px 18px 16px;
box-shadow:0 14px 24px rgba(0,0,0,.5);border-top:10px solid #7a4a21;position:relative}
.lote .num{position:absolute;top:-26px;right:14px;background:#b3402a;color:#fff;
padding:3px 12px;border-radius:2px;font-size:13px;letter-spacing:1px;transform:rotate(2deg)}
.lote h2{margin:2px 0 2px;font-size:21px}
.cat{font-style:italic;color:#7a5a33;font-size:14px}
.cadeia{margin:12px 0;padding:0;list-style:none;border-left:2px solid #c9973f}
.cadeia li{padding:3px 0 3px 14px;position:relative;font-size:14px}
.cadeia li::before{content:"";position:absolute;left:-6px;top:9px;width:10px;height:10px;
border-radius:50%;background:#7a4a21}
.lance{font-size:26px;margin:10px 0 2px}
.lance small{font-size:13px;color:#7a5a33}
.detalhe{font-size:14px;line-height:1.55}
.alerta{background:#f8d9d2;border:1px solid #b3402a;color:#7c2413;border-radius:3px;
padding:8px 10px;font-size:14px;margin-top:10px}
button{margin-top:14px;background:#4a2c12;color:#f3e2c2;border:2px solid #c9973f;
padding:10px 16px;font-family:inherit;font-size:15px;border-radius:3px;cursor:pointer}
button:hover{background:#6b421c}
footer{padding:0 28px 30px;color:#cdb894;font-size:13px}
</style></head><body>
<header>
<div><h1>ARA 593 · Antiguidades &amp; Leilões
<small>mesa do leiloeiro local — peças, procedência registrada, lances e teto</small></h1></div>
<div class="mesa" aria-hidden="true">
<div>
<svg class="martelo" id="martelo" width="190" height="110" viewBox="0 0 190 110">
<g transform="rotate(-18 150 90)">
<rect x="18" y="18" width="86" height="40" rx="9" fill="#6b421c"/>
<rect x="18" y="18" width="16" height="40" fill="#c9973f"/>
<rect x="88" y="18" width="16" height="40" fill="#c9973f"/>
<rect x="52" y="52" width="18" height="58" rx="7" fill="#8a5a2b"/>
</g></svg>
<div class="base"></div></div>
<div><div class="plaqueta" id="plaqueta"><span>plaqueta</span><b>13</b><span>sua</span></div>
<div class="cabo"></div></div>
</div>
</header>
<p class="ressalva"><strong>Ressalva honesta:</strong> este agente não avalia autenticidade nem valor
de nenhuma peça; ele só organiza os registros informados pelo usuário (procedência declarada,
lances, teto e comissão). Tudo roda só em 127.0.0.1:5930, sem rede externa.</p>
<main id="lotes">Carregando os lotes da demo…</main>
<footer id="rodape"></footer>
<script>
let catalogo=null;
const reais=v=>v.toLocaleString('pt-BR',{style:'currency',currency:'BRL'});
function desenhar(resumo){
  const main=document.getElementById('lotes');main.innerHTML='';
  for(const p of resumo.pecas){
    const el=document.createElement('section');el.className='lote';
    const cadeia=p.procedencia.length
      ? '<ul class="cadeia">'+p.procedencia.map(e=>'<li><strong>'+e.ano+'</strong> — '+e.dono+': '+e.evento+'</li>').join('')+'</ul>'
      : '<p class="detalhe"><em>Sem procedência registrada pelo usuário.</em></p>';
    const alertas=p.alertas.map(a=>'<div class="alerta">⚠ '+a+'</div>').join('');
    el.innerHTML='<span class="num">LOTE '+p.id+'</span><h2>'+p.nome+'</h2>'
      +'<div class="cat">'+p.categoria+' · procedência: '+p.elosProcedencia+' elos, '+p.anosCobertos+' anos cobertos</div>'
      +cadeia
      +'<div class="lance">'+(p.numLances?reais(p.maiorLance):'sem lances')
      +(p.plaquetaLider?' <small>plaqueta '+p.plaquetaLider+' · '+p.numLances+' lances</small>':'')+'</div>'
      +'<div class="detalhe">Próximo lance sugerido: <strong>'+reais(p.proximoLanceSugerido)+'</strong><br>'
      +'Teto que você definiu: '+reais(p.teto)+' · margem: '+reais(p.margemAteOTeto)+'<br>'
      +(p.numLances?'Se arrematar agora: '+reais(p.maiorLance)+' + comissão '+reais(p.comissaoEstimada)
        +' = <strong>'+reais(p.totalSeArrematar)+'</strong>':'')+'</div>'
      +alertas
      +'<button data-lote="'+p.id+'" data-valor="'+p.proximoLanceSugerido+'">Levantar a plaqueta 13 · '
      +reais(p.proximoLanceSugerido)+'</button>';
    main.appendChild(el);
  }
  document.getElementById('rodape').textContent=resumo.totalPecas+' peças · '+resumo.totalLances
    +' lances · '+resumo.pecasAcimaDoTeto+' acima do teto · total estimado dos arremates '
    +reais(resumo.totalArrematesEstimado)+' — '+resumo.ressalva;
  main.querySelectorAll('button').forEach(b=>b.onclick=()=>darLance(+b.dataset.lote,+b.dataset.valor));
}
async function darLance(lote,valor){
  const plaqueta=document.getElementById('plaqueta'),martelo=document.getElementById('martelo');
  plaqueta.classList.add('levantada');
  catalogo.lances.push({pecaId:lote,plaqueta:'13',valor:valor});
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({catalogo:catalogo})});
  desenhar(await r.json());
  setTimeout(()=>{martelo.classList.add('batendo');
    setTimeout(()=>{martelo.classList.remove('batendo');plaqueta.classList.remove('levantada')},260)},350);
}
fetch('/api/demo').then(r=>r.json()).then(d=>{catalogo=d.catalogo;desenhar(d.resumo)});
</script></body></html>
`
