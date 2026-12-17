package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1248 — Supplier Assistant</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 8% -10%,#4c1d95,transparent),radial-gradient(820px 520px at 112% 112%,#581c87,transparent),#120826;color:#f3efff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(196,181,253,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ddd6fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#8b5cf6,#d946ef);color:#fff;box-shadow:0 0 18px #a855f766}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#c4b5fd;max-width:760px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:20px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.28);border-radius:22px;padding:16px;backdrop-filter:blur(12px)}
.kpi b{font-size:34px;display:block}.kpi span{color:#c4b5fd;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.grid{display:grid;grid-template-columns:minmax(300px,1.25fr) minmax(280px,1fr);gap:18px;margin-top:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.28);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.lane{position:relative;padding-left:26px}.lane:before{content:"";position:absolute;left:9px;top:8px;bottom:8px;width:4px;border-radius:4px;background:repeating-linear-gradient(180deg,#a855f7 0 14px,#3b1470 14px 28px)}
.job{position:relative;width:100%;text-align:left;border:1px solid rgba(196,181,253,.3);background:rgba(30,12,64,.72);color:#f3efff;border-radius:20px;padding:15px 17px;margin:0 0 12px;cursor:pointer;font:inherit}
.job:before{content:"";position:absolute;left:-24px;top:22px;width:14px;height:14px;border-radius:50%;background:#a855f7;box-shadow:0 0 14px #d946ef;border:2px solid #ede9fe}
.job.sel{outline:2px solid #d946ef;background:rgba(76,29,149,.75)}
.job .top{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;align-items:center}
.tag{font-size:11px;font-weight:800;letter-spacing:.06em;text-transform:uppercase;border-radius:999px;padding:4px 10px;background:#7c3aed;color:#fff}
.tag.urgent{background:#db2777}.tag.due_soon{background:#9333ea}.tag.recurring_due{background:#6366f1}
.meta{color:#c4b5fd;font-size:13px;margin-top:6px;line-height:1.5}
.bar{height:9px;border-radius:9px;background:rgba(255,255,255,.12);margin-top:10px;overflow:hidden}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#8b5cf6,#e879f9);border-radius:9px}
pre{white-space:pre-wrap;word-break:break-word;background:#0d051f;border:1px solid rgba(196,181,253,.3);border-radius:18px;padding:16px;line-height:1.55;font-family:ui-monospace,monospace;font-size:13.5px}
.check{display:flex;flex-wrap:wrap;gap:10px;align-items:center;padding:10px 12px;border-radius:14px;background:rgba(255,255,255,.05);margin-top:8px}
.check input{width:19px;height:19px;accent-color:#a855f7}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(196,181,253,.35);background:#0d051f;color:#f3efff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#8b5cf6,#d946ef);color:#fff;cursor:pointer;margin-top:12px;box-shadow:0 0 20px #a855f755}
.note{color:#b7a6e8;font-size:14px;line-height:1.55;margin-top:16px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1248</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="items"></span><b id="k-items">–</b></div>
<div class="kpi"><span data-i18n="inqueue"></span><b id="k-queue">–</b></div>
<div class="kpi"><span data-i18n="urgentk"></span><b id="k-urgent">–</b></div>
<div class="kpi"><span data-i18n="estimated"></span><b id="k-cost">–</b></div></div>
<div class="grid">
<section class="card"><h2 data-i18n="queue"></h2><p class="note" data-i18n="selecthint"></p><div class="lane" id="queue"></div></section>
<section class="card"><h2 data-i18n="draft"></h2><p class="note" data-i18n="notsent"></p><pre id="draft">–</pre>
<button class="btn" id="copy" data-i18n="copy"></button><span id="copymsg" class="note"></span>
<h2 data-i18n="checklist"></h2><div class="bar"><i id="progress" style="width:0%"></i></div>
<p class="note"><span data-i18n="progress"></span>: <strong id="progressn">0%</strong></p><div id="checks"></div></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="plan"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Supplier Assistant",subtitle:"An automation queue for repetitive supplier work: recurring draft orders, restock reminders from minimum stock and lead time, follow-up checklists and message drafts — local and private, nothing is sent.",items:"Items tracked",inqueue:"In the queue",urgentk:"Urgent",estimated:"Estimated total",queue:"Automation queue",selecthint:"Select a job to see its supplier draft and follow-up checklist.",draft:"Message draft",notsent:"Draft only — review and send it yourself; ARA 1248 never contacts suppliers.",copy:"Copy draft",copied:"Copied.",checklist:"Follow-up checklist",progress:"Checklist progress",try:"Plan with your items",tryhint:"Paste JSON like the example ({\"items\":[...]}) and build the queue locally.",plan:"Build queue",limits:"Honest limits: ARA 1248 generates local drafts and plans only. It does not send orders, sign anything, or replace human approval, contracts, price negotiation or your purchasing policy. Estimates use the prices you provide.",urgent:"urgent",due_soon:"due soon",recurring_due:"recurring due",ok:"ok",stock:"stock",reorder:"reorder point",orderqty:"draft order",units:"units",orderby:"order within",days:"days",below_min:"below minimum stock",lead_time_risk:"stock may run out during lead time",below_reorder:"below reorder point",recurring_due_r:"recurring cycle due",confirm_price:"Confirm current price",confirm_lead_time:"Confirm lead time and availability",human_approval:"Get human approval",schedule_delivery:"Schedule delivery",follow_up_receipt:"Follow up until receipt",okmsg:"Queue updated.",err:"Invalid JSON or items."},
pt:{title:"Assistente de Fornecedores",subtitle:"Uma fila de automação para o trabalho repetitivo com fornecedores: rascunhos de pedidos recorrentes, lembretes de reposição por estoque mínimo e prazo, checklists de follow-up e rascunhos de mensagem — local e privado, nada é enviado.",items:"Itens acompanhados",inqueue:"Na fila",urgentk:"Urgentes",estimated:"Total estimado",queue:"Fila de automação",selecthint:"Selecione um item para ver o rascunho ao fornecedor e o checklist de follow-up.",draft:"Rascunho de mensagem",notsent:"Só rascunho — revise e envie você mesmo; o ARA 1248 nunca contata fornecedores.",copy:"Copiar rascunho",copied:"Copiado.",checklist:"Checklist de follow-up",progress:"Progresso do checklist",try:"Planeje com seus itens",tryhint:"Cole JSON como o exemplo ({\"items\":[...]}) e monte a fila localmente.",plan:"Montar fila",limits:"Limites honestos: o ARA 1248 gera apenas rascunhos e planos locais. Não envia pedidos, não assina nada e não substitui aprovação humana, contratos, negociação de preço nem sua política de compras. As estimativas usam os preços que você informa.",urgent:"urgente",due_soon:"vence logo",recurring_due:"recorrente vencido",ok:"ok",stock:"estoque",reorder:"ponto de reposição",orderqty:"rascunho de pedido",units:"unidades",orderby:"pedir em até",days:"dias",below_min:"abaixo do estoque mínimo",lead_time_risk:"estoque pode acabar durante o prazo",below_reorder:"abaixo do ponto de reposição",recurring_due_r:"ciclo recorrente vencido",confirm_price:"Confirmar preço atual",confirm_lead_time:"Confirmar prazo e disponibilidade",human_approval:"Obter aprovação humana",schedule_delivery:"Agendar entrega",follow_up_receipt:"Acompanhar até o recebimento",okmsg:"Fila atualizada.",err:"JSON ou itens inválidos."},
es:{title:"Asistente de Proveedores",subtitle:"Una cola de automatización para el trabajo repetitivo con proveedores: borradores de pedidos recurrentes, recordatorios de reposición por stock mínimo y plazo, listas de seguimiento y borradores de mensaje — local y privado, no se envía nada.",items:"Artículos seguidos",inqueue:"En la cola",urgentk:"Urgentes",estimated:"Total estimado",queue:"Cola de automatización",selecthint:"Selecciona un elemento para ver su borrador al proveedor y la lista de seguimiento.",draft:"Borrador de mensaje",notsent:"Solo borrador — revísalo y envíalo tú; ARA 1248 nunca contacta proveedores.",copy:"Copiar borrador",copied:"Copiado.",checklist:"Lista de seguimiento",progress:"Progreso de la lista",try:"Planifica con tus artículos",tryhint:"Pega JSON como el ejemplo ({\"items\":[...]}) y arma la cola localmente.",plan:"Armar cola",limits:"Límites honestos: ARA 1248 genera solo borradores y planes locales. No envía pedidos, no firma nada y no sustituye la aprobación humana, los contratos, la negociación de precios ni tu política de compras. Las estimaciones usan los precios que aportas.",urgent:"urgente",due_soon:"vence pronto",recurring_due:"recurrente vencido",ok:"ok",stock:"stock",reorder:"punto de reposición",orderqty:"borrador de pedido",units:"unidades",orderby:"pedir en",days:"días",below_min:"bajo el stock mínimo",lead_time_risk:"el stock puede acabarse durante el plazo",below_reorder:"bajo el punto de reposición",recurring_due_r:"ciclo recurrente vencido",confirm_price:"Confirmar precio actual",confirm_lead_time:"Confirmar plazo y disponibilidad",human_approval:"Obtener aprobación humana",schedule_delivery:"Programar entrega",follow_up_receipt:"Seguir hasta la recepción",okmsg:"Cola actualizada.",err:"JSON o artículos no válidos."}};
let lang=localStorage.getItem("ara1248-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0,custom=null; const done=new Set();
const esc=s=>String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
function reasonKey(r){return r==="recurring_due"?"recurring_due_r":r;}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-items").textContent=d.count;
 document.getElementById("k-queue").textContent=d.orders.length;
 document.getElementById("k-urgent").textContent=d.urgent;
 document.getElementById("k-cost").textContent=d.estimated_cost.toFixed(2);
 if(sel>=d.orders.length)sel=0;
 document.getElementById("queue").innerHTML=d.orders.map((o,i)=>{
  const pct=o.reorder_point>0?Math.min(100,o.stock/o.reorder_point*100):100;
  return '<button class="job'+(i===sel?" sel":"")+'" data-i="'+i+'"><span class="top"><strong>'+esc(o.name)+'</strong><span class="tag '+o.status+'">'+t[o.status]+'</span></span>'
  +'<span class="meta">'+esc(o.supplier)+' · '+t.stock+' '+o.stock+' · '+t.reorder+' '+o.reorder_point+'<br>'
  +t.orderqty+': <strong>'+o.suggested_qty+' '+t.units+'</strong> · '+t.orderby+' '+o.order_by_in_days+' '+t.days+'<br>'
  +o.reasons.map(r=>t[reasonKey(r)]).join(" · ")+'</span><span class="bar"><i style="width:'+pct+'%"></i></span></button>';}).join("");
 document.querySelectorAll(".job").forEach(b=>b.onclick=()=>{sel=+b.dataset.i;render();});
 const cur=d.orders[sel];
 const draft=cur?d.drafts.find(x=>x.supplier===cur.supplier):null;
 document.getElementById("draft").textContent=draft?draft.message:"–";
 const checks=cur?cur.checklist:[];
 document.getElementById("checks").innerHTML=checks.map((c,i)=>'<label class="check"><input type="checkbox" data-c="'+sel+"-"+i+'"'+(done.has(sel+"-"+i)?" checked":"")+'>'+t[c]+'</label>').join("");
 document.querySelectorAll("[data-c]").forEach(cb=>cb.onchange=()=>{cb.checked?done.add(cb.dataset.c):done.delete(cb.dataset.c);render();});
 const pct=checks.length?Math.round(checks.filter((c,i)=>done.has(sel+"-"+i)).length/checks.length*100):0;
 document.getElementById("progress").style.width=pct+"%";
 document.getElementById("progressn").textContent=pct+"%";}
async function load(){try{
  let r;
  if(custom){const body=JSON.parse(custom);body.lang=lang;
   r=await fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});}
  else r=await fetch("/api/demo?lang="+lang);
  if(!r.ok)throw 0; data=await r.json(); apply();}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1248-lang",lang);apply();load();});
document.getElementById("run").onclick=async()=>{custom=document.getElementById("input").value;sel=0;done.clear();await load();
 if(data)document.getElementById("msg").textContent=I18N[lang].okmsg;};
document.getElementById("copy").onclick=async()=>{try{await navigator.clipboard.writeText(document.getElementById("draft").textContent);
 document.getElementById("copymsg").textContent=" "+I18N[lang].copied;}catch(e){}};
document.getElementById("input").value=JSON.stringify({items:[{supplier:"Café Serra Alta",sku:"CAF-1KG",name:"Coffee beans 1 kg",stock:6,min_stock:10,daily_use:1.5,lead_time_days:4,pack_size:6,unit_price:42.9,last_order_days_ago:21,recurring_every_days:14}]},null,2);
apply();load();
</script></body></html>`
