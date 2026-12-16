package main

// PaginaHTML: painel de instrumentos escuro premium, acento vermelho neon.
// Medidores semicirculares grandes (SVG gerado no navegador a partir da API),
// pílulas de navegação, cartões de vidro. Sem CDN, sem rede externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 184 · Carro sem Mistério</title>
<style>
:root{--fundo:#07080c;--vidro:rgba(255,255,255,.045);--borda:rgba(255,255,255,.09);
--texto:#f5f6f8;--muted:#9aa3b2;--vermelho:#ff2d3f;--ambar:#ffb02e;--verde:#37e08b}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;
background:radial-gradient(900px 500px at 85% -10%,rgba(255,45,63,.22),transparent 60%),
radial-gradient(700px 500px at -10% 110%,rgba(255,45,63,.10),transparent 60%),var(--fundo);color:var(--texto)}
header{display:flex;align-items:center;gap:16px;padding:26px 34px 6px;flex-wrap:wrap}
.logo{width:52px;height:52px;border-radius:16px;background:linear-gradient(145deg,#ff2d3f,#8f0f1d);
display:grid;place-items:center;font-weight:900;font-size:20px;box-shadow:0 0 28px rgba(255,45,63,.45)}
h1{margin:0;font-size:30px;letter-spacing:-.5px}h1 span{color:var(--vermelho)}
.sub{color:var(--muted);margin-top:2px}
nav{display:flex;gap:10px;padding:18px 34px 4px;flex-wrap:wrap}
nav button{border:1px solid var(--borda);background:var(--vidro);color:var(--texto);
padding:9px 18px;border-radius:999px;cursor:pointer;font-size:14px;backdrop-filter:blur(8px)}
nav button.ativo{background:var(--vermelho);border-color:var(--vermelho);font-weight:700;
box-shadow:0 0 18px rgba(255,45,63,.5)}
main{padding:22px 34px 40px;display:grid;gap:20px}
.painel{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:20px}
.cartao{background:var(--vidro);border:1px solid var(--borda);border-radius:24px;padding:22px;
backdrop-filter:blur(10px);box-shadow:0 18px 40px rgba(0,0,0,.35)}
.cartao h3{margin:0 0 4px;font-size:15px;color:var(--muted);text-transform:uppercase;letter-spacing:1.5px}
.grande{font-size:56px;font-weight:900;letter-spacing:-2px;line-height:1}
.grande small{font-size:18px;color:var(--muted);letter-spacing:0}
.medidor{display:block;margin:6px auto 0}
.lista{display:grid;gap:12px}
.item{display:flex;align-items:center;gap:16px;background:var(--vidro);border:1px solid var(--borda);
border-radius:18px;padding:14px 18px;flex-wrap:wrap}
.item b{font-size:17px}.item .det{color:var(--muted);font-size:14px}
.selo{margin-left:auto;padding:5px 14px;border-radius:999px;font-size:12px;font-weight:800;letter-spacing:1px}
.vencido{background:rgba(255,45,63,.16);color:#ff5c6c;border:1px solid rgba(255,45,63,.5)}
.proximo{background:rgba(255,176,46,.14);color:var(--ambar);border:1px solid rgba(255,176,46,.45)}
.ok{background:rgba(55,224,139,.12);color:var(--verde);border:1px solid rgba(55,224,139,.4)}
.barra{flex-basis:100%;height:10px;border-radius:99px;background:#1b1f29;overflow:hidden}
.barra i{display:block;height:100%;border-radius:99px}
.alerta{border-left:4px solid var(--vermelho)}
.alerta.urgente{border-left-color:var(--ambar)}.alerta.agendar{border-left-color:#4da3ff}
.alerta.observar{border-left-color:#5b6474}
.alerta p{margin:6px 0 0;color:#cfd6e1;line-height:1.5}
label{display:block;color:var(--muted);font-size:13px;margin:14px 0 6px}
input,textarea{width:100%;background:#10131b;border:1px solid var(--borda);color:var(--texto);
border-radius:14px;padding:12px 14px;font-size:15px;font-family:inherit}
button.acao{margin-top:18px;background:var(--vermelho);color:#fff;border:0;padding:13px 26px;
border-radius:999px;font-size:15px;font-weight:800;cursor:pointer;box-shadow:0 0 22px rgba(255,45,63,.45)}
.oculto{display:none}footer{padding:0 34px 30px;color:var(--muted);font-size:13px}
</style></head><body>
<header><div class="logo">184</div><div>
<h1>Carro <span>sem Mistério</span></h1>
<div class="sub">Manutenção básica e sinais de alerta — painel local, seus dados não saem daqui.</div>
</div></header>
<nav>
<button data-aba="painel" class="ativo">Painel</button>
<button data-aba="manutencao">Manutenção</button>
<button data-aba="sinais">Sinais de alerta</button>
<button data-aba="analisar">Analisar meu carro</button>
</nav>
<main>
<section id="aba-painel">
<div class="painel">
<div class="cartao"><h3>Saúde do carro</h3><div class="grande" id="saude">–<small>/100</small></div>
<svg class="medidor" id="med-saude" width="220" height="125" viewBox="0 0 220 125"></svg></div>
<div class="cartao"><h3>Odômetro</h3><div class="grande" id="km">–<small> km</small></div>
<p class="sub" id="veiculo"></p><p class="sub" id="parada"></p></div>
<div class="cartao"><h3>Custo do urgente</h3><div class="grande" id="custo">–</div>
<p class="sub" id="resumo"></p></div>
</div></section>
<section id="aba-manutencao" class="oculto"><div class="lista" id="itens"></div></section>
<section id="aba-sinais" class="oculto"><div class="lista" id="alertas"></div></section>
<section id="aba-analisar" class="oculto"><div class="cartao">
<h3>Seu carro, seus números</h3>
<label>Veículo</label><input id="f-veiculo" value="Meu carro">
<label>Km atual</label><input id="f-km" type="number" value="68450">
<label>Itens (JSON: nome, ultimo_km, intervalo_km, custo_estimado)</label>
<textarea id="f-itens" rows="6">[{"nome":"Óleo do motor","ultimo_km":61200,"intervalo_km":7500,"custo_estimado":320},{"nome":"Pastilhas de freio","ultimo_km":45000,"intervalo_km":30000,"custo_estimado":450}]</textarea>
<label>Sinais observados (um por linha)</label>
<textarea id="f-sinais" rows="3">pedal de freio macio</textarea>
<button class="acao" id="btn-analisar">Analisar agora</button>
<p class="sub" id="erro"></p>
</div></section>
</main>
<footer>ARA 184 · local e privado (127.0.0.1:1840) · intervalos são estimativas — confira o manual do seu carro. Sinal “pare” é pare de verdade.</footer>
<script>
const $=id=>document.getElementById(id);
const cor={vencido:"#ff2d3f",proximo:"#ffb02e",ok:"#37e08b"};
function medidor(pct){
  const r=88,cx=110,cy=112,ang=Math.PI*(1-Math.min(pct,100)/100);
  const x=cx+r*Math.cos(ang),y=cy-r*Math.sin(ang);
  const c=pct>=70?"#37e08b":pct>=45?"#ffb02e":"#ff2d3f";
  $("med-saude").innerHTML=
   '<path d="M22 112 A88 88 0 0 1 198 112" fill="none" stroke="#1b1f29" stroke-width="16" stroke-linecap="round"/>'+
   '<path d="M22 112 A88 88 0 0 1 '+x.toFixed(1)+' '+y.toFixed(1)+'" fill="none" stroke="'+c+'" stroke-width="16" stroke-linecap="round"/>'+
   '<line x1="110" y1="112" x2="'+(110+64*Math.cos(ang)).toFixed(1)+'" y2="'+(112-64*Math.sin(ang)).toFixed(1)+'" stroke="#f5f6f8" stroke-width="4" stroke-linecap="round"/>'+
   '<circle cx="110" cy="112" r="9" fill="#f5f6f8"/>';
}
function moeda(v){return v.toLocaleString("pt-BR",{style:"currency",currency:"BRL"})}
function mostrar(r){
  $("saude").innerHTML=r.saude+"<small>/100</small>";medidor(r.saude);
  $("km").innerHTML=r.km_atual.toLocaleString("pt-BR")+"<small> km</small>";
  $("veiculo").textContent=r.veiculo+" · referência "+r.referencia;
  $("parada").textContent="Próxima parada: "+r.proxima_parada;
  $("custo").textContent=moeda(r.custo_urgente);
  $("resumo").textContent=r.vencidos+" vencido(s) · "+r.proximos+" próximo(s)";
  $("itens").innerHTML=r.itens.map(it=>
    '<div class="item"><b>'+it.nome+'</b><span class="det">vence aos '+it.vence_km.toLocaleString("pt-BR")+' km · '+
    (it.faltam_km<=0?"venceu há "+(-it.faltam_km).toLocaleString("pt-BR")+" km":"faltam "+it.faltam_km.toLocaleString("pt-BR")+" km")+
    ' · ~'+moeda(it.custo_estimado)+'</span><span class="selo '+it.status+'">'+it.status.toUpperCase()+' · '+Math.round(it.uso_pct)+'%</span>'+
    '<div class="barra"><i style="width:'+Math.min(it.uso_pct,100)+'%;background:'+cor[it.status]+'"></i></div></div>').join("");
  $("alertas").innerHTML=r.alertas.length?r.alertas.map(a=>
    '<div class="item alerta '+a.gravidade+'"><b>'+a.sinal+'</b><span class="det">'+a.sistema+'</span>'+
    '<span class="selo '+(a.gravidade==="pare"?"vencido":a.gravidade==="urgente"?"proximo":"ok")+'">'+a.gravidade.toUpperCase()+'</span>'+
    '<p style="flex-basis:100%">'+a.acao+'</p></div>').join("")
    :'<div class="item"><b>Nenhum sinal informado.</b><span class="det">Silêncio também é diagnóstico.</span></div>';
}
document.querySelectorAll("nav button").forEach(b=>b.onclick=()=>{
  document.querySelectorAll("nav button").forEach(x=>x.classList.toggle("ativo",x===b));
  ["painel","manutencao","sinais","analisar"].forEach(a=>$("aba-"+a).classList.toggle("oculto",a!==b.dataset.aba));
});
$("btn-analisar").onclick=async()=>{
  try{
    const corpo={veiculo:$("f-veiculo").value,km_atual:+$("f-km").value,referencia:"hoje",
      itens:JSON.parse($("f-itens").value),
      sinais:$("f-sinais").value.split("\n").filter(s=>s.trim())};
    const resp=await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(corpo)});
    const dados=await resp.json();
    if(!resp.ok)throw new Error(dados.erro||resp.status);
    $("erro").textContent="";mostrar(dados);
    document.querySelector('[data-aba="painel"]').click();
  }catch(e){$("erro").textContent="Erro: "+e.message}
};
fetch("/api/demo").then(r=>r.json()).then(mostrar);
</script></body></html>
`
