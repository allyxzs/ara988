package main

// Página-objeto: trincheira de escavação vista de cima — grade de terra
// com cordas, etiquetas numeradas, pincel e corte lateral das camadas.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 988 · Arqueologia Digital</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,serif;color:#3a2c1c;
    background:linear-gradient(#d9c49a,#c8ab76 40%,#b18f57)}
  header{padding:24px 16px 6px;text-align:center}
  h1{margin:0;font-size:34px;letter-spacing:1px}
  .slogan{font-style:italic;margin:6px 0}
  .selo{display:inline-block;background:#fff3d6;border:2px dashed #8a5a2b;color:#8a5a2b;
    padding:3px 12px;transform:rotate(-1.5deg);font-weight:bold}
  main{max-width:1020px;margin:16px auto 42px;padding:0 16px;display:grid;
    grid-template-columns:1fr 230px;gap:18px}
  @media(max-width:760px){main{grid-template-columns:1fr}}
  .trincheira{background:#a87f4e;border:6px solid #6e4f2a;box-shadow:inset 0 0 60px rgba(60,35,10,.55),0 12px 30px rgba(60,35,10,.35);padding:16px;position:relative}
  .grade{display:grid;grid-template-columns:repeat(8,1fr);gap:3px}
  .cel{aspect-ratio:1;position:relative;border:2px solid rgba(255,243,214,.65);cursor:pointer}
  .cel:hover{outline:3px solid #fff3d6}
  .etiqueta{position:absolute;top:3px;left:3px;background:#fff8e7;border:1px solid #3a2c1c;
    border-radius:50%;width:24px;height:24px;display:grid;place-items:center;font-size:13px}
  .tipo{position:absolute;bottom:2px;left:0;right:0;text-align:center;font-size:11px;color:#2e2113}
  .corte{background:#efe3cb;border:3px solid #6e4f2a;padding:12px}
  .camada{padding:10px 8px;margin:6px 0;border:1px solid #8a6f4d;cursor:pointer}
  .camada.ativa{outline:3px solid #8a5a2b;font-weight:bold}
  .c0{background:#d9c49a}.c1{background:#b98d5a}.c2{background:#7d5a38;color:#fff3d6}
  button{font:inherit;width:100%;padding:10px;background:#6e4f2a;color:#fff3d6;border:0;cursor:pointer;margin-top:8px}
  #leitura{background:#fff8e7;border:2px solid #8a6f4d;padding:12px;margin-top:14px;min-height:74px}
  .pincel{font-size:30px;position:absolute;right:8px;top:-22px;transform:rotate(24deg)}
  footer{text-align:center;padding:0 16px 30px;font-size:13px}
</style></head><body>
<header><h1>⛏ Arqueologia Digital</h1>
<p class="slogan">passado reconstruído com escaneamento e IA — ARA 988</p>
<span class="selo">SÍTIO FICTÍCIO · SIMULAÇÃO ROTULADA</span></header>
<main>
  <section class="trincheira"><span class="pincel" title="pincel de escavação">🖌</span>
    <div class="grade" id="grade"></div>
    <div id="leitura">Escavando com o pincel… clique numa célula ou filtre por camada.</div>
  </section>
  <aside class="corte"><h2 style="margin:4px 0">Corte lateral</h2>
    <div id="camadas"></div>
    <button id="todas">Mostrar todas as camadas</button>
    <p style="font-size:13px">Véu claro = incerteza da reconstrução. Célula vazia é hipótese, não ausência comprovada.</p>
  </aside>
</main>
<footer>Roda só em 127.0.0.1:9880 · nenhum sítio real · escavação de verdade exige autorização e profissionais.</footer>
<script>
const cores={'cerâmica':'#b56545','osso':'#e8dcc0','pedra lascada':'#7d7466','metal':'#5d6e7a','vidro':'#5f8a7a','carvão':'#33302c'};
let dados=null, filtro=null;
function desenhar(){
  const r=dados.resultado;
  const frags={};
  dados.camadas_detalhe.forEach((c,ci)=>{
    if(filtro!==null && filtro!==ci) return;
    c.fragmentos.forEach(f=>{const k=f.x+','+f.y;(frags[k]=frags[k]||[]).push({...f,camada:c.nome});});
  });
  document.getElementById('grade').innerHTML=r.celulas.map(c=>{
    const lista=frags[c.x+','+c.y]||[];
    const cor=lista.length?(cores[lista[0].tipo]||'#cdb894'):'#cdb894';
    return '<div class="cel" data-x="'+c.x+'" data-y="'+c.y+'" style="background:linear-gradient(rgba(255,248,231,'+(c.incerteza*.55)+'),rgba(255,248,231,'+(c.incerteza*.55)+')),'+cor+'">'
      +(lista.length?'<span class="etiqueta">'+lista.length+'</span><span class="tipo">'+lista[0].tipo+'</span>':'')
      +'</div>';
  }).join('');
  document.querySelectorAll('.cel').forEach(el=>el.onclick=()=>{
    const x=+el.dataset.x,y=+el.dataset.y;
    const cel=r.celulas[y*r.largura+x];
    const lista=frags[x+','+y]||[];
    document.getElementById('leitura').textContent=
      'Célula ('+x+','+y+') · '+cel.fragmentos+' fragmentos no total · dominante: '+cel.tipo_dominante+
      ' · incerteza '+cel.incerteza.toFixed(3).replace('.',',')+
      (lista.length?'\n'+lista.map(f=>f.id+' '+f.tipo+' ('+f.camada+', confiança '+f.confianca+')').join(' · ')
                   :'\nNada numerado aqui neste filtro — hipótese aberta, não ausência comprovada.');
  });
  document.getElementById('camadas').innerHTML=dados.camadas_detalhe.map((c,i)=>
    '<div class="camada c'+i+(filtro===i?' ativa':'')+'" data-i="'+i+'">'+c.nome+'<br><small>'
    +c.profundidade_cm+' cm · '+c.fragmentos.length+' fragmentos</small></div>').join('');
  document.querySelectorAll('.camada').forEach(el=>el.onclick=()=>{filtro=+el.dataset.i;desenhar();});
}
fetch('/api/demo').then(r=>r.json()).then(d=>{
  dados=d;desenhar();
  document.getElementById('leitura').textContent=d.resultado.leitura;
});
document.getElementById('todas').onclick=()=>{filtro=null;desenhar();};
</script></body></html>
`
