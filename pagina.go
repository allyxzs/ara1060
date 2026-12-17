package main

// Trilingual dashboard page (EN default, PT/ES selector, saved preference).
const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Urban Mobility Monitor — ARA 1060</title>
<style>
:root{--accent:#c6f542;--accent2:#2dd4bf;--bg:#070b12;--card:rgba(255,255,255,.055);--line:rgba(255,255,255,.11);--text:#eef4f8;--muted:#9db0bd}
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);background:radial-gradient(900px 480px at 85% -10%,#c6f54233,transparent 60%),radial-gradient(700px 420px at -10% 110%,#2dd4bf26,transparent 55%),var(--bg);min-height:100vh}
.wrap{max-width:1180px;margin:0 auto;padding:26px 20px 40px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:flex-start;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:min(100%,320px)}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(135deg,var(--accent),var(--accent2));display:grid;place-items:center;font-weight:900;color:#06121a;font-size:19px;box-shadow:0 10px 30px #c6f54255;flex:none}
h1{font-size:clamp(26px,4vw,40px);margin:0;line-height:1.05;letter-spacing:-.02em}
.sub{color:var(--muted);margin:6px 0 0;max-width:640px;line-height:1.45}
.pills{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.pill{border:1px solid var(--line);background:var(--card);color:var(--muted);border-radius:999px;padding:8px 14px;font-size:13px;backdrop-filter:blur(10px)}
.pill b{color:var(--accent)}
.langs{display:flex;gap:6px;background:var(--card);border:1px solid var(--line);border-radius:999px;padding:5px;backdrop-filter:blur(10px)}
.langs button{border:0;background:transparent;color:var(--muted);font-weight:700;border-radius:999px;padding:7px 13px;cursor:pointer;font-size:13px}
.langs button.on{background:var(--accent);color:#06121a}
.grid{display:grid;gap:16px;margin-top:22px}
.card{background:var(--card);border:1px solid var(--line);border-radius:22px;padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.card h2{margin:0 0 6px;font-size:17px}.hint{color:var(--muted);font-size:13.5px;line-height:1.5;margin:0}
.big{font-size:clamp(34px,5vw,54px);font-weight:850;letter-spacing:-.03em;line-height:1}
.big small{font-size:15px;color:var(--muted);font-weight:600;letter-spacing:0}
.accent{color:var(--accent)}.muted{color:var(--muted)}
input[type=range]{width:100%;accent-color:var(--accent);height:28px}
label.lab{display:flex;justify-content:space-between;gap:10px;flex-wrap:wrap;font-size:13.5px;color:var(--muted);margin-top:14px}
label.lab b{color:var(--text);font-variant-numeric:tabular-nums}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.09);overflow:hidden}
.bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,var(--accent),var(--accent2));transition:width .35s ease}
footer{color:var(--muted);font-size:13px;line-height:1.55;margin-top:20px}
button.act{border:0;border-radius:999px;background:var(--accent);color:#06121a;font-weight:800;padding:11px 18px;cursor:pointer;font-size:14px}
button.ghost{border:1px solid var(--line);border-radius:999px;background:transparent;color:var(--text);font-weight:700;padding:10px 16px;cursor:pointer;font-size:14px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:18px}
.corridors{display:grid;grid-template-columns:repeat(auto-fit,minmax(250px,1fr));gap:14px;margin-top:16px}
.cor{border:1px solid var(--line);border-radius:18px;padding:16px;background:rgba(255,255,255,.03)}
.cor .top{display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap;align-items:center}
.cor .name{font-weight:800}.cor .speed{font-size:38px;font-weight:850;letter-spacing:-.02em;margin:8px 0 2px}
.cor .meta{color:var(--muted);font-size:13px;line-height:1.6}
.badge{border-radius:999px;padding:4px 11px;font-size:12px;font-weight:800;color:#10160a}
.b-ok{background:#c6f542}.b-warn{background:#ffb020}.b-alert{background:#ff5c5c;color:#fff}
.alertrow{display:flex;gap:10px;flex-wrap:wrap;align-items:center;padding:10px 0;border-top:1px solid var(--line);font-size:14.5px}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="logo">1060</div>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <div class="pills">
    <span class="pill">ARA <b>1060</b> · 127.0.0.1:10600</span>
    <nav class="langs" aria-label="Language">
      <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
    </nav>
  </div>
</header>

<main class="grid">
  <section class="card">
    <div class="kpis">
      <div><div class="hint" data-i18n="avgSpeed"></div><div class="big accent"><span id="avg">–</span> <small data-i18n="kmh"></small></div></div>
      <div><div class="hint" data-i18n="congestion"></div><div class="big"><span id="cong">–</span><small>/100</small></div></div>
      <div><div class="hint" data-i18n="buses"></div><div class="big"><span id="buses">–</span></div></div>
      <div><div class="hint" data-i18n="bikes"></div><div class="big"><span id="bikes">–</span></div></div>
    </div>
    <label class="lab"><span data-i18n="stress"></span><b id="stressV"></b></label>
    <input type="range" id="stress" min="0" max="70" step="5" value="0">
    <p style="margin:8px 0 0"><button class="ghost" id="reset" data-i18n="reset"></button></p>
  </section>
  <section class="card">
    <h2 data-i18n="heroTitle"></h2><p class="hint" data-i18n="heroHint"></p>
    <div id="corridors" class="corridors"></div>
  </section>
  <section class="card">
    <h2 data-i18n="alerts"></h2>
    <div id="alerts" style="margin-top:12px"></div>
  </section>
</main>

<footer><span data-i18n="demoNote"></span><br><span data-i18n="footer"></span></footer>
</div>
<script>
const I18N = /*I18N_START*/{"en":{"title":"Urban Mobility Monitor","subtitle":"Corridor speeds, bus frequency, bike counts and alerts in one dark control room — from snapshots you supply, computed locally.","demoNote":"Demo corridors are fictional. This agent does not fetch live traffic; feed it your own counts via the API or CLI.","footer":"Local and private: this page talks only to 127.0.0.1:10600 on your machine. No cloud, no telemetry.","heroTitle":"Corridors now","heroHint":"Speed against target per corridor. Drag the stress slider to simulate a citywide slowdown.","stress":"Simulated slowdown","avgSpeed":"Average speed","congestion":"Congestion index","buses":"Buses / hour","bikes":"Bikes counted","alerts":"Alerts","noAlerts":"No alerts — everything flowing.","kmh":"km/h","ok":"Flowing","warn":"Attention","alert":"Alert","reason_slow":"well below target speed","reason_below_target":"below target speed","reason_incident":"incident reported","reason_incidents":"multiple incidents","reason_flowing":"flowing","reset":"Reset demo","perHour":"/h"},"pt":{"title":"Monitor de Mobilidade Urbana","subtitle":"Velocidades dos corredores, frequência de ônibus, contagem de bikes e alertas numa central escura — a partir de registros que você fornece, calculados localmente.","demoNote":"Os corredores da demo são fictícios. Este agente não busca tráfego ao vivo; alimente com suas contagens via API ou CLI.","footer":"Local e privado: esta página fala só com 127.0.0.1:10600 na sua máquina. Sem nuvem, sem telemetria.","heroTitle":"Corredores agora","heroHint":"Velocidade contra a meta por corredor. Arraste o controle de estresse para simular uma lentidão geral na cidade.","stress":"Lentidão simulada","avgSpeed":"Velocidade média","congestion":"Índice de congestionamento","buses":"Ônibus / hora","bikes":"Bikes contadas","alerts":"Alertas","noAlerts":"Sem alertas — tudo fluindo.","kmh":"km/h","ok":"Fluindo","warn":"Atenção","alert":"Alerta","reason_slow":"bem abaixo da velocidade-meta","reason_below_target":"abaixo da velocidade-meta","reason_incident":"incidente relatado","reason_incidents":"múltiplos incidentes","reason_flowing":"fluindo","reset":"Restaurar demo","perHour":"/h"},"es":{"title":"Monitor de Movilidad Urbana","subtitle":"Velocidades de corredores, frecuencia de buses, conteo de bicis y alertas en una central oscura — desde registros que tú aportas, calculados localmente.","demoNote":"Los corredores de la demo son ficticios. Este agente no busca tráfico en vivo; aliméntalo con tus conteos vía API o CLI.","footer":"Local y privado: esta página habla solo con 127.0.0.1:10600 en tu máquina. Sin nube, sin telemetría.","heroTitle":"Corredores ahora","heroHint":"Velocidad contra la meta por corredor. Arrastra el control de estrés para simular una lentitud general en la ciudad.","stress":"Lentitud simulada","avgSpeed":"Velocidad media","congestion":"Índice de congestión","buses":"Buses / hora","bikes":"Bicis contadas","alerts":"Alertas","noAlerts":"Sin alertas — todo fluyendo.","kmh":"km/h","ok":"Fluyendo","warn":"Atención","alert":"Alerta","reason_slow":"muy por debajo de la velocidad meta","reason_below_target":"por debajo de la velocidad meta","reason_incident":"incidente reportado","reason_incidents":"múltiples incidentes","reason_flowing":"fluyendo","reset":"Restablecer demo","perHour":"/h"}}/*I18N_END*/;
let LANG = localStorage.getItem("ara1060-lang") || "en";
if (!I18N[LANG]) LANG = "en";
const LOCALES = {en:"en-US", pt:"pt-BR", es:"es-ES"};
function t(k) { return (I18N[LANG] && I18N[LANG][k]) || I18N.en[k] || k; }
function fmt(n, d) { return Number(n).toLocaleString(LOCALES[LANG], {minimumFractionDigits:d||0, maximumFractionDigits:d||0}); }
function applyLang(l) {
  LANG = I18N[l] ? l : "en";
  localStorage.setItem("ara1060-lang", LANG);
  document.documentElement.lang = LANG === "pt" ? "pt-BR" : LANG;
  document.title = t("title") + " — ARA 1060";
  document.querySelectorAll("[data-i18n]").forEach(el => { el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll(".langs button").forEach(b => b.classList.toggle("on", b.dataset.lang === LANG));
  if (window.onLang) window.onLang(LANG);
}
document.querySelectorAll(".langs button").forEach(b => b.addEventListener("click", () => applyLang(b.dataset.lang)));

let demo = null, last = null;
async function load() {
  const r = await fetch("/api/demo");
  demo = (await r.json()).input;
  run();
}
async function run() {
  if (!demo) return;
  const stress = +document.getElementById("stress").value;
  document.getElementById("stressV").textContent = "-" + fmt(stress) + "%";
  const input = {corridors: demo.corridors.map(c => ({...c, speed_kmh: Math.round(c.speed_kmh * (100 - stress)) / 100}))};
  const r = await fetch("/api/monitor", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(input)});
  last = await r.json();
  render();
}
function render() {
  if (!last) return;
  document.getElementById("avg").textContent = fmt(last.avg_speed_kmh, 1);
  document.getElementById("cong").textContent = fmt(last.congestion_index);
  document.getElementById("buses").textContent = fmt(last.total_buses_per_hour);
  document.getElementById("bikes").textContent = fmt(last.total_bikes);
  document.getElementById("corridors").innerHTML = last.corridors.map(c => '
    <article class="cor"><div class="top"><span class="name">${c.name}</span>
      <span class="badge b-${c.status}">${t(c.status)}</span></div>
      <div class="speed">${fmt(c.speed_kmh)} <small class="muted" style="font-size:14px">/ ${fmt(c.target_kmh)} ${t("kmh")}</small></div>
      <div class="bar"><i style="width:${Math.min(100, c.ratio*100).toFixed(0)}%"></i></div>
      <p class="meta">${c.mode.toUpperCase()} · ${fmt(c.buses_per_hour)} ${t("buses").toLowerCase()} · ${fmt(c.bike_count)} ${t("bikes").toLowerCase()}</p>
    </article>').join("");
  const bad = last.corridors.filter(c => c.status !== "ok");
  document.getElementById("alerts").innerHTML = bad.length
    ? bad.map(c => '<div class="alertrow"><span class="badge b-${c.status}">${t(c.status)}</span><b>${c.name}</b><span class="muted">${t("reason_"+c.reason)} · ${fmt(c.speed_kmh)} ${t("kmh")}</span></div>').join("")
    : '<p class="hint">${t("noAlerts")}</p>';
}
document.getElementById("stress").addEventListener("input", run);
document.getElementById("reset").addEventListener("click", () => { document.getElementById("stress").value = 0; run(); });
window.onLang = () => render();
load();

applyLang(LANG);
</script>
</body>
</html>
`
