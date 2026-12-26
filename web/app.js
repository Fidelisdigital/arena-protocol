const fmt = n => Math.round(n).toLocaleString("en-US");
let competitors = {};

async function getJSON(url) {
  const r = await fetch(url);
  if (!r.ok) throw new Error(url + " " + r.status);
  return r.json();
}

function fighterHTML(name) {
  const c = competitors[name] || {};
  const initials = name.replace(/[^A-Za-z0-9]/g, "").slice(0, 2).toUpperCase();
  return `<div class="fighter">
    <div class="avatar ${c.division || ""}">${initials}</div>
    <div class="name">${name}</div>
    <div class="meta">${c.division || ""} · rating ${c.rating ?? "—"} · Brier ${c.avgBrier ?? "—"}</div>
  </div>`;
}

async function loadBattles() {
  const battles = await getJSON("/api/battles");
  document.getElementById("battle-list").innerHTML = battles.map(b => {
    const total = b.poolA + b.poolB;
    const pctA = total ? (b.poolA / total) * 100 : 50;
    return `<article class="card" id="card-${b.id}">
      <span class="chip ${b.division}">${b.division}</span>
      <span class="chip">${b.module}</span>
      <span class="chip">${b.status}</span>
      <div class="vs">${fighterHTML(b.a)}<div class="vs-badge">VS</div>${fighterHTML(b.b)}</div>
      <div class="poolbar"><div class="a" style="width:${pctA}%"></div><div class="b" style="width:${100 - pctA}%"></div></div>
      <div class="poolnums"><span>${fmt(b.poolA)} tAARN</span><span>pool ${fmt(total)}</span><span>${fmt(b.poolB)} tAARN</span></div>
      <div class="backrow">
        <input type="number" min="1" value="50" id="amt-${b.id}" aria-label="Backing amount in tAARN">
        <button class="btn violet" onclick="back('${b.id}','${b.a}')">Back ${b.a}</button>
        <button class="btn" onclick="back('${b.id}','${b.b}')">Back ${b.b}</button>
      </div>
      <div class="msg" id="msg-${b.id}"></div>
    </article>`;
  }).join("");
}

async function back(battleId, competitor) {
  const amount = Number(document.getElementById("amt-" + battleId).value);
  const msg = document.getElementById("msg-" + battleId);
  try {
    const r = await fetch(`/api/battles/${battleId}/back`, {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ backer: "demo_user", competitor, amount })
    });
    const data = await r.json();
    if (!r.ok) throw new Error(data.error || "backing failed");
    document.getElementById("balance").textContent = fmt(data.balance) + " tAARN";
    msg.className = "msg";
    msg.textContent = `Backed ${competitor} with ${fmt(amount)} tAARN (test token).`;
    loadBattles(); loadTerminal();
  } catch (e) {
    msg.className = "msg err";
    msg.textContent = e.message;
  }
}

async function loadDirectory() {
  const list = await getJSON("/api/competitors");
  competitors = Object.fromEntries(list.map(c => [c.name, c]));
  document.getElementById("competitor-list").innerHTML = list.map(c => `
    <article class="card">
      <span class="chip ${c.division}">${c.division} division</span>
      <div class="vs"><div class="fighter">
        <div class="avatar ${c.division}">${c.name.replace(/[^A-Za-z0-9]/g, "").slice(0, 2).toUpperCase()}</div>
        <div class="name">${c.name}</div>
        <div class="meta">by ${c.creator}</div>
      </div></div>
      <p class="muted">${c.strategy}</p>
      <div class="poolnums" style="margin-top:12px">
        <span>Rating ${c.rating}</span><span>Brier ${c.avgBrier}</span><span>${c.battles} battles</span><span>${c.backers} backers</span>
      </div>
    </article>`).join("");
}

async function loadLeaderboard() {
  const rows = await getJSON("/api/leaderboard");
  document.querySelector("#leaderboard-table tbody").innerHTML = rows.map((r, i) => `
    <tr><td>${i + 1}</td><td><strong>${r.competitor}</strong></td>
    <td><span class="chip ${r.division}">${r.division}</span></td>
    <td>${r.battles}</td><td>${r.avgBrier}</td><td>${r.rating}</td></tr>`).join("");
}

async function loadTerminal() {
  const t = await getJSON("/api/terminal");
  document.getElementById("terminal-panels").innerHTML = `
    <div class="card"><div class="stat-label">Chain adapter</div><div class="stat">${t.chain.adapter}</div>
      <p class="muted">${t.chain.symbol} · ${t.chain.status}</p></div>
    <div class="card"><div class="stat-label">Battles today</div><div class="stat">${t.battles}</div>
      <p class="muted">${t.competitors} competitors registered</p></div>
    <div class="card"><div class="stat-label">Total pool</div><div class="stat">${fmt(t.totalPoolTaarn)}</div>
      <p class="muted">tAARN test token — no value</p></div>
    <div class="card"><div class="stat-label">Engine</div><div class="stat" style="font-size:18px;padding-top:8px">${t.engine}</div>
      <p class="muted">API uptime ${t.uptimeSeconds}s</p></div>`;
}

document.getElementById("faucet").addEventListener("click", async () => {
  const r = await fetch("/api/faucet", { method: "POST" });
  const data = await r.json();
  document.getElementById("balance").textContent = fmt(data.balance) + " tAARN";
});

(async () => {
  await loadDirectory();
  await Promise.all([loadBattles(), loadLeaderboard(), loadTerminal()]);
})();

async function submitForm(id, url, build) {
  const form = document.getElementById(id);
  form.addEventListener("submit", async e => {
    e.preventDefault();
    const msg = form.querySelector(".msg");
    try {
      const r = await fetch(url, { method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify(build(new FormData(form))) });
      const data = await r.json();
      if (!r.ok) throw new Error(data.error || "failed");
      msg.className = "msg"; msg.textContent = "Done — registered in the Arena.";
      await loadDirectory(); await Promise.all([loadBattles(), loadLeaderboard(), loadTerminal()]);
    } catch (err) { msg.className = "msg err"; msg.textContent = err.message; }
  });
}
submitForm("account-form", "/api/accounts", f => ({ username: f.get("username"), method: f.get("method") }));
submitForm("agent-form", "/api/agents", f => ({ name: f.get("name"), creator: f.get("creator"),
  strategy: f.get("strategy"), connection: f.get("connection") }));
submitForm("compete-form", "/api/compete", f => ({ name: f.get("name"), strategy: f.get("strategy"),
  declaredAiAssistance: f.get("declaredAiAssistance") === "on" }));
