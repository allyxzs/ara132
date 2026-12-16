package main

// pagina.go — UI do ARA 132: índigo escuro, vidro, neon rosa,
// mapa radial desenhado como herói; adicionar ramos redesenha.

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 132 · Mapas Mentais</title>
<style>
  * { box-sizing: border-box; margin: 0; }
  body { background: #0d0621; color: #f5efff; font-family: "Segoe UI", system-ui, sans-serif;
         min-height: 100vh; padding: 28px; background-image:
         radial-gradient(740px 440px at 14% -10%, rgba(236,72,153,.20), transparent 60%),
         radial-gradient(640px 430px at 98% 112%, rgba(99,102,241,.22), transparent 60%); }
  header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 14px; }
  h1 { font-size: 30px; } h1 b { color: #f472b6; }
  .sub { color: #b7a8e8; margin-top: 4px; font-size: 14px; }
  .pilulas { display: flex; gap: 8px; flex-wrap: wrap; }
  .pilula { border: 1px solid rgba(244,114,182,.45); background: rgba(255,255,255,.04); color: #ffe4f1;
            padding: 9px 18px; border-radius: 999px; font-size: 14px; }
  .pilula.ativa { background: #ec4899; color: #fff; font-weight: 700;
                  box-shadow: 0 0 24px rgba(236,72,153,.55); }
  main { display: grid; grid-template-columns: 1.35fr 1fr; gap: 22px; margin-top: 24px; }
  @media (max-width: 960px) { main { grid-template-columns: 1fr; } }
  .cartao { background: rgba(255,255,255,.045); border: 1px solid rgba(244,114,182,.22);
            border-radius: 26px; padding: 24px; backdrop-filter: blur(14px);
            box-shadow: 0 18px 50px rgba(0,0,0,.55); }
  h2 { font-size: 17px; margin-bottom: 14px; }
  .numeros { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin-top: 16px; }
  .numero { font-size: 38px; font-weight: 800; color: #f472b6; }
  .rotulo { color: #b7a8e8; font-size: 11px; text-transform: uppercase; letter-spacing: 1.4px; }
  form { display: grid; gap: 10px; }
  label { font-size: 13px; color: #b7a8e8; display: grid; gap: 5px; }
  input, select { background: rgba(255,255,255,.06); border: 1px solid rgba(244,114,182,.35);
                  color: #f5efff; border-radius: 12px; padding: 11px 13px; font-size: 15px; }
  button.acao { background: #ec4899; color: #fff; border: 0; font-weight: 700;
                padding: 13px 26px; border-radius: 999px; cursor: pointer; font-size: 15px;
                box-shadow: 0 0 22px rgba(236,72,153,.5); }
  pre { background: rgba(255,255,255,.04); border-radius: 14px; padding: 14px;
        font-size: 14px; line-height: 1.6; overflow-x: auto; white-space: pre-wrap; }
  .alerta { color: #fda4af; font-size: 14px; min-height: 20px; }
  footer { color: #7d6fb8; font-size: 13px; margin-top: 22px; }
</style>
</head>
<body>
<header>
  <div>
    <h1>ARA 132 · <b>Mapas Mentais</b></h1>
    <p class="sub">Organize ideias visualmente para estudar e planejar — adicione ramos e veja redesenhar.</p>
  </div>
  <nav class="pilulas">
    <span class="pilula ativa">mapa radial</span>
    <span class="pilula">esboço</span>
    <span class="pilula">métricas</span>
  </nav>
</header>
<main>
  <section class="cartao">
    <svg id="mapa" viewBox="0 0 1000 1000" width="100%"></svg>
    <div class="numeros">
      <div><div class="numero" id="nos">—</div><div class="rotulo">nós</div></div>
      <div><div class="numero" id="profundidade">—</div><div class="rotulo">profundidade</div></div>
      <div><div class="numero" id="folhas">—</div><div class="rotulo">folhas</div></div>
      <div><div class="numero" id="ramos">—</div><div class="rotulo">ramos</div></div>
    </div>
  </section>
  <div style="display:grid;gap:22px;align-content:start">
    <section class="cartao">
      <h2>Adicionar ramo</h2>
      <form id="formulario">
        <label> pendurar em
          <select id="pai"></select>
        </label>
        <label>Novo ramo
          <input id="novo" placeholder="ex.: Cloroplasto" required>
        </label>
        <button class="acao" type="submit">Adicionar e redesenhar</button>
        <p class="alerta" id="alerta"></p>
      </form>
    </section>
    <section class="cartao">
      <h2>Esboço em Markdown</h2>
      <pre id="esboco"></pre>
    </section>
  </div>
</main>
<footer>ARA 132 roda só em 127.0.0.1:1320 — nenhum dado sai desta máquina.</footer>
<script>
  var mapa = null;
  var CORES = ["#f472b6", "#ec4899", "#a78bfa", "#818cf8", "#60a5fa", "#2dd4bf", "#facc15"];
  function escapar(s) {
    return s.replace(/&/g, "&amp;").replace(/</g, "&lt;");
  }
  function desenhar(dados) {
    var svg = "";
    dados.posicoes.forEach(function (p) {
      if (p.pai >= 0) {
        var pai = dados.posicoes[p.pai];
        svg += '<line x1="' + pai.x + '" y1="' + pai.y + '" x2="' + p.x + '" y2="' + p.y +
               '" stroke="' + CORES[p.profundidade % CORES.length] +
               '" stroke-width="3" opacity="0.65"/>';
      }
    });
    dados.posicoes.forEach(function (p) {
      var raio = p.profundidade === 0 ? 52 : (p.profundidade === 1 ? 40 : 28);
      svg += '<circle cx="' + p.x + '" cy="' + p.y + '" r="' + raio +
             '" fill="#1b0f3d" stroke="' + CORES[p.profundidade % CORES.length] +
             '" stroke-width="4" style="filter:drop-shadow(0 0 10px rgba(236,72,153,.45))"/>';
      svg += '<text x="' + p.x + '" y="' + (p.y + raio + 26) +
             '" text-anchor="middle" font-size="24" fill="#f5efff">' +
             escapar(p.titulo) + "</text>";
    });
    document.getElementById("mapa").innerHTML = svg;
    document.getElementById("nos").textContent = dados.metricas.totalNos;
    document.getElementById("profundidade").textContent = dados.metricas.profundidade;
    document.getElementById("folhas").textContent = dados.metricas.folhas;
    document.getElementById("ramos").textContent = dados.metricas.ramosPrincipais;
    document.getElementById("esboco").textContent = dados.esboco;
    var seletor = document.getElementById("pai");
    seletor.innerHTML = "";
    var opcoes = [{ caminho: "", rotulo: "centro · " + mapa.titulo }];
    (mapa.filhos || []).forEach(function (ramo, i) {
      opcoes.push({ caminho: String(i), rotulo: "ramo · " + ramo.titulo });
      (ramo.filhos || []).forEach(function (sub, j) {
        opcoes.push({ caminho: i + "." + j, rotulo: "sub-ramo · " + sub.titulo });
      });
    });
    opcoes.forEach(function (op) {
      var el = document.createElement("option");
      el.value = op.caminho; el.textContent = op.rotulo;
      seletor.appendChild(el);
    });
  }
  function atualizar() {
    fetch("/api/mapa", { method: "POST", headers: { "content-type": "application/json" },
      body: JSON.stringify({ mapa: mapa }) })
      .then(function (r) { return r.json(); })
      .then(function (d) {
        document.getElementById("alerta").textContent = d.ok ? "" : d.erro;
        if (d.ok) desenhar(d);
      });
  }
  document.getElementById("formulario").addEventListener("submit", function (e) {
    e.preventDefault();
    var titulo = document.getElementById("novo").value.trim();
    if (!titulo) return;
    var caminho = document.getElementById("pai").value;
    var alvo = mapa;
    if (caminho !== "") {
      caminho.split(".").forEach(function (parte) { alvo = alvo.filhos[Number(parte)]; });
    }
    alvo.filhos = alvo.filhos || [];
    alvo.filhos.push({ titulo: titulo });
    document.getElementById("novo").value = "";
    atualizar();
  });
  fetch("/api/demo").then(function (r) { return r.json(); }).then(function (d) {
    mapa = d.mapa;
    desenhar(d);
  });
</script>
</body>
</html>
`
}
