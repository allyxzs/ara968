package main

// Página do ARA 968: carta náutica de pergaminho com rosa dos ventos,
// grade lat/lon, boias amarelas clicáveis e setas de corrente animadas;
// ao lado, o diário de bordo. Objeto único, sem CDN, sem rede externa.

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 968 — Oceanos Inteligentes · carta náutica</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,serif;color:#43301f}background:#c9b586;background-image:repeating-linear-gradient(87deg,#c9b586 0 60px,#c2ab7c 60px 120px)}
header{padding:20px 28px 2px}h1{margin:0;font-size:30px}
.sub{font-style:italic;color:#6b5a3e}
.aviso{margin:12px 28px;padding:9px 14px;background:#fdf8ea;border-left:6px solid #b3542e;
border-radius:3px;font-size:14px;max-width:1180px}
main{display:grid;grid-template-columns:1.3fr .7fr;gap:22px;padding:6px 28px 28px;max-width:1240px}
@media(max-width:900px){main{grid-template-columns:1fr}}
.carta{background:#e9dfc4;border:3px solid #8a6b42;border-radius:6px;padding:14px;
box-shadow:0 16px 34px rgba(67,48,31,.4);
background-image:radial-gradient(circle at 18% 22%,rgba(169,143,95,.25),transparent 34%),
radial-gradient(circle at 84% 78%,rgba(169,143,95,.22),transparent 38%)}
.carta svg{width:100%;height:auto;display:block}
.boia{cursor:pointer}.boia:hover polygon{stroke:#43301f;stroke-width:3}
.corrente{stroke-dasharray:6 5;animation:flui 1.6s linear infinite}
@keyframes flui{to{stroke-dashoffset:-22}}
.diario{background:#fdf8ea;border:1px solid #c9b586;border-left:10px solid #8a6b42;
border-radius:4px;padding:18px 20px;box-shadow:0 16px 34px rgba(67,48,31,.3)}
.diario h2{margin:0 0 4px;font-size:21px;font-variant:small-caps;letter-spacing:1px}
label{display:block;font-size:13px;margin:12px 0 3px;color:#6b5a3e}
input[type=range]{width:100%;accent-color:#2c5f7c}
button{margin-top:14px;width:100%;padding:12px;font-family:inherit;font-size:16px;cursor:pointer;
background:#2c5f7c;color:#fdf8ea;border:2px solid #1e4359;border-radius:8px}
button:hover{background:#356e8f}
.ficha{margin-top:16px;border-top:1px dashed #a98f5f;padding-top:12px;font-size:15px;line-height:1.55}
.ficha b{font-size:19px}
.resumo{display:flex;flex-wrap:wrap;gap:9px;margin-top:14px}
.selo{background:#fffaf0;border:1px solid #c9b586;border-top:5px solid #e8b64c;border-radius:3px;
padding:7px 11px;transform:rotate(-.6deg)}
.selo b{display:block;font-size:19px}.selo span{font-size:12px;color:#6b5a3e}
.alertas{margin:12px 0 0;padding-left:18px;font-size:14px;color:#7c3519}
footer{color:#5d4c33;font-size:13px;padding:0 28px 24px}
</style></head><body>
<header><h1>ARA 968 · Oceanos Inteligentes</h1>
<div class="sub">mares monitorados por sensores e satélites — na carta de pergaminho</div></header>
<p class="aviso"><strong>Simulação rotulada:</strong> as boias são fictícias e os valores
(temperatura, pH, correntes, ondas) vêm de fórmulas de brinquedo com incerteza explícita.
Nenhum sensor ou satélite real é consultado. Clique numa boia para ler a ficha dela.</p>
<main>
<section class="carta" aria-label="Carta náutica">
<svg id="carta" viewBox="0 0 760 470" role="img" aria-label="Carta náutica com boias amarelas e correntes">
<path d="M30 30 Q120 110 96 220 Q76 330 140 440 L30 440 Z" fill="#d8c69c" stroke="#a98f5f"/>
<text x="46" y="250" font-size="14" fill="#8a6b42" font-style="italic">terra firme</text>
<text x="46" y="270" font-size="12" fill="#8a6b42" font-style="italic">(fictícia)</text>
<g id="grade"></g>
<g id="rosa" transform="translate(668 92)"></g>
<g id="boias"></g>
<rect x="30" y="30" width="700" height="410" fill="none" stroke="#8a6b42" stroke-width="2.5"/>
</svg>
</section>
<section class="diario" aria-label="Diário de bordo">
<h2>Diário de bordo</h2>
<label>Aquecimento do mar <b id="vaq">+0,90 °C</b>
<input id="aq" type="range" min="0" max="3" step="0.1" value="0.9"></label>
<label>Acidificação <b id="vac">−0,08 pH</b>
<input id="ac" type="range" min="0" max="0.5" step="0.02" value="0.08"></label>
<label>Correnteza <b id="vco">1,0×</b>
<input id="co" type="range" min="0.4" max="2.6" step="0.1" value="1"></label>
<button id="navegar">⚓ Lançar as boias</button>
<div class="resumo" id="resumo"></div>
<div class="ficha" id="ficha">Clique numa boia amarela da carta para ler a ficha dela.</div>
<ul class="alertas" id="alertas"></ul>
</section>
</main>
<footer>Local e privado: só 127.0.0.1:9680, sem rede externa, sem telemetria.
API: <code>GET /api/health</code> · <code>GET /api/demo</code> · <code>POST /api/monitorar</code></footer>
<script>
const $=id=>document.getElementById(id);
const fmt=(v,c=1)=>(v>=0?"":"−")+Math.abs(v).toFixed(c).replace(".",",");
$("aq").addEventListener("input",()=>$("vaq").textContent="+"+fmt(+$("aq").value,2)+" °C");
$("ac").addEventListener("input",()=>$("vac").textContent="−"+fmt(+$("ac").value,2)+" pH");
$("co").addEventListener("input",()=>$("vco").textContent=fmt(+$("co").value)+"×");
const px=lon=>30+(lon+56)/38*700, py=lat=>30+(6-lat)/42*410;
(function grade(){
 let s="";
 for(let lon=-50;lon<=-20;lon+=10)
  s+='<line x1="'+px(lon)+'" y1="30" x2="'+px(lon)+'" y2="440" stroke="#b9c4a8" stroke-dasharray="4 4"/>'+
     '<text x="'+px(lon)+'" y="458" font-size="11" text-anchor="middle" fill="#6b5a3e">'+lon+'°</text>';
 for(let lat=-30;lat<=0;lat+=10)
  s+='<line x1="30" y1="'+py(lat)+'" x2="730" y2="'+py(lat)+'" stroke="#b9c4a8" stroke-dasharray="4 4"/>'+
     '<text x="24" y="'+(py(lat)+4)+'" font-size="11" text-anchor="end" fill="#6b5a3e">'+lat+'°</text>';
 $("grade").innerHTML=s;
 let r='<text y="-46" font-size="16" text-anchor="middle" fill="#43301f">N</text>';
 for(let k=0;k<8;k++){const a=k*Math.PI/4,raio=k%2?22:40;
  r+='<line x1="0" y1="0" x2="'+(raio*Math.sin(a))+'" y2="'+(-raio*Math.cos(a))+
     '" stroke="#8a6b42" stroke-width="2"/>';}
 r+='<circle r="5" fill="#b3542e"/>';
 $("rosa").innerHTML=r;
})();
let boiasAtuais=[];
function ficha(b){
 $("ficha").innerHTML="<b>Boia "+b.nome+"</b> (fictícia)<br>"+
  "posição "+fmt(b.lat)+"°, "+fmt(b.lon)+"° · temperatura "+fmt(b.temp_c)+" °C ± "+
  fmt(b.temp_incerteza_c,2)+" (anomalia "+(b.anomalia_c>=0?"+":"")+fmt(b.anomalia_c,2)+" °C)<br>"+
  "pH "+fmt(b.ph,2)+" · salinidade "+fmt(b.salinidade_psu)+" PSU<br>"+
  "corrente "+fmt(b.corrente_ms,2)+" m/s para "+fmt(b.corrente_dir_graus,0)+"° · ondas "+
  fmt(b.ondas_m)+" m"+(b.alerta?"<br><strong>Alerta:</strong> "+b.alerta:"");
}
function desenhar(r){
 boiasAtuais=r.boias;
 $("boias").innerHTML=r.boias.map((b,i)=>{
  const x=px(b.lon),y=py(b.lat),a=b.corrente_dir_graus*Math.PI/180,
        comp=20+b.corrente_ms*30,x2=x+comp*Math.sin(a),y2=y-comp*Math.cos(a);
  return '<line class="corrente" x1="'+x+'" y1="'+y+'" x2="'+x2+'" y2="'+y2+
   '" stroke="#2c5f7c" stroke-width="2.5"/><circle cx="'+x2+'" cy="'+y2+'" r="3.4" fill="#2c5f7c"/>'+
   '<g class="boia" data-i="'+i+'"><polygon points="'+x+','+(y-15)+' '+(x-10)+','+(y+9)+' '+
   (x+10)+','+(y+9)+'" fill="'+(b.alerta?"#b3542e":"#e8b64c")+'" stroke="#8a6b42" stroke-width="1.8"/>'+
   '<rect x="'+(x-8)+'" y="'+(y+9)+'" width="16" height="5" fill="#b3542e"/>'+
   '<text x="'+x+'" y="'+(y+30)+'" font-size="12" text-anchor="middle" fill="#43301f">'+
   b.nome+" "+fmt(b.temp_c)+"°C</text></g>";}).join("");
 document.querySelectorAll(".boia").forEach(g=>
  g.addEventListener("click",()=>ficha(boiasAtuais[+g.dataset.i])));
 $("resumo").innerHTML=[[fmt(r.temp_media_c)+" °C","temperatura média"],
  [(r.anomalia_media_c>=0?"+":"")+fmt(r.anomalia_media_c,2)+" °C","anomalia média"],
  [fmt(r.ph_medio,2),"pH médio"],[fmt(r.corrente_media_ms,2)+" m/s","corrente média"]]
  .map(([v,k])=>'<div class="selo"><b>'+v+'</b><span>'+k+'</span></div>').join("");
 $("alertas").innerHTML=r.alertas.map(a=>"<li>"+a+"</li>").join("");
 if(r.boias.length)ficha(r.boias[0]);
}
async function navegar(){
 const corpo={aquecimento_c:+$("aq").value,acidificacao_ph:+$("ac").value,
  correnteza:+$("co").value};
 const r=await fetch("/api/monitorar",{method:"POST",
  headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
 desenhar(await r.json());
}
$("navegar").addEventListener("click",navegar);
fetch("/api/demo").then(r=>r.json()).then(desenhar);
</script></body></html>
`
