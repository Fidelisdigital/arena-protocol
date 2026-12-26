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
  document.getElementById("battle-list").innerHTML = battles.length ? battles.map(b => {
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
  }).join("") : `<div class="card"><h3>No battles yet</h3><p class="muted">Create competitors below, create a battle above, or load demo data.</p></div>`;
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
      const uname = new FormData(form).get("username");
      if (uname) { localStorage.setItem("arena-username", uname); await loadProfile();
        document.getElementById("profile").scrollIntoView({ behavior: "smooth" }); }
      await loadDirectory(); await Promise.all([loadBattles(), loadLeaderboard(), loadTerminal()]);
    } catch (err) { msg.className = "msg err"; msg.textContent = err.message; }
  });
}
submitForm("account-form", "/api/accounts", f => ({ username: f.get("username"), method: f.get("method") }));
submitForm("agent-form", "/api/agents", f => ({ name: f.get("name"), creator: f.get("creator"),
  strategy: f.get("strategy"), connection: f.get("connection") }));
submitForm("compete-form", "/api/compete", f => ({ name: f.get("name"), strategy: f.get("strategy"),
  declaredAiAssistance: f.get("declaredAiAssistance") === "on" }));

let battlesCache = [];
async function loadForecast() {
  battlesCache = await getJSON("/api/battles");
  const sel = document.getElementById("fc-battle");
  sel.innerHTML = battlesCache.map(b =>
    `<option value="${b.id}">${b.a} vs ${b.b} (${b.division})</option>`).join("");
  const render = () => {
    const b = battlesCache.find(x => x.id === sel.value);
    if (!b) { document.getElementById("fc-questions").innerHTML =
      '<p class="muted">No battles yet — load demo data or create one.</p>'; return; }
    document.getElementById("fc-competitor").innerHTML =
      [b.a, b.b].map(n => `<option>${n}</option>`).join("");
    document.getElementById("fc-questions").innerHTML = b.questions.map((q, i) => `
      <div class="qrow"><span>${q}</span>
      <input type="range" min="1" max="99" value="50" id="q-${i}"
        oninput="document.getElementById('pct-${i}').textContent=this.value+'%'">
      <span class="pct" id="pct-${i}">50%</span></div>`).join("");
    document.getElementById("fc-outcomes").innerHTML = b.questions.map((q, i) => `
      <label class="orow"><input type="checkbox" id="o-${i}"> ${q}</label>`).join("");
  };
  sel.addEventListener("change", render);
  render();
}
document.getElementById("fc-submit").addEventListener("click", async () => {
  const msg = document.getElementById("fc-msg");
  const probabilities = Array.from({length: 10}, (_, i) =>
    Number(document.getElementById("q-" + i).value) / 100);
  try {
    const r = await fetch(`/api/battles/${document.getElementById("fc-battle").value}/forecast`, {
      method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({ competitor: document.getElementById("fc-competitor").value, probabilities })});
    const data = await r.json();
    if (!r.ok) throw new Error(data.error || "submit failed");
    msg.className = "msg"; msg.textContent = "Forecast committed. Reveal at 12:00 WAT.";
  } catch (e) { msg.className = "msg err"; msg.textContent = "Error: " + e.message; console.error(e); }
});
document.getElementById("fc-settle").addEventListener("click", async () => {
  const msg = document.getElementById("fc-settle-msg");
  const outcomes = Array.from({length: 10}, (_, i) =>
    document.getElementById("o-" + i).checked ? 1 : 0);
  try {
    const r = await fetch(`/api/battles/${document.getElementById("fc-battle").value}/settle`, {
      method: "POST", headers: {"Content-Type": "application/json"},
      body: JSON.stringify({ outcomes })});
    const data = await r.json();
    if (!r.ok) throw new Error(data.error || "settle failed");
    const s = data.settlement;
    msg.className = "msg";
    msg.textContent = s.status === "settled"
      ? `Settled — ${s.reason}. Scores: ` + Object.entries(s.scores).map(([k,v]) => `${k} ${v.toFixed(4)}`).join(", ")
      : `Refunded — ${s.reason}.`;
    await loadBattles(); await loadTerminal();
  } catch (e) { msg.className = "msg err"; msg.textContent = "Error: " + e.message; console.error(e); }
});
loadForecast();

document.getElementById("load-demo").addEventListener("click", async () => {
  await fetch("/api/demo", { method: "POST" });
  await loadDirectory(); await Promise.all([loadBattles(), loadLeaderboard(), loadTerminal(), loadForecast()]);
});
document.getElementById("battle-form").addEventListener("submit", async e => {
  e.preventDefault();
  const f = new FormData(e.target), msg = e.target.querySelector(".msg");
  const r = await fetch("/api/battles-create", { method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ a: f.get("a"), b: f.get("b"), division: f.get("division") }) });
  const data = await r.json();
  if (!r.ok) { msg.className = "msg err"; msg.textContent = data.error; return; }
  msg.className = "msg"; msg.textContent = "Battle created.";
  await loadBattles(); await loadForecast();
});

// Phase 1 embedded wallet: Ed25519 via WebCrypto, AES-GCM encrypted at rest.
const hexOf = buf => [...new Uint8Array(buf)].map(b => b.toString(16).padStart(2, "0")).join("");
let walletPair = null;
async function deriveKey(password, salt) {
  const base = await crypto.subtle.importKey("raw", new TextEncoder().encode(password), "PBKDF2", false, ["deriveKey"]);
  return crypto.subtle.deriveKey({ name: "PBKDF2", salt, iterations: 150000, hash: "SHA-256" },
    base, { name: "AES-GCM", length: 256 }, false, ["encrypt", "decrypt"]);
}
document.getElementById("wallet-create").addEventListener("click", async () => {
  const msg = document.getElementById("wallet-msg"), out = document.getElementById("wallet-out");
  const password = document.getElementById("wallet-password").value;
  try {
    walletPair = await crypto.subtle.generateKey({ name: "Ed25519" }, true, ["sign", "verify"]);
    const pub = await crypto.subtle.exportKey("raw", walletPair.publicKey);
    const hash = await crypto.subtle.digest("SHA-256", pub);
    const address = hexOf(hash.slice(0, 20));
    let stored = "not stored (no password given)";
    if (password) {
      const pkcs8 = await crypto.subtle.exportKey("pkcs8", walletPair.privateKey);
      const salt = crypto.getRandomValues(new Uint8Array(16));
      const iv = crypto.getRandomValues(new Uint8Array(12));
      const key = await deriveKey(password, salt);
      const cipher = await crypto.subtle.encrypt({ name: "AES-GCM", iv }, key, pkcs8);
      localStorage.setItem("arena-wallet", JSON.stringify({
        address, publicKey: hexOf(pub), salt: hexOf(salt), iv: hexOf(iv), cipher: hexOf(cipher) }));
      stored = "encrypted in this browser (AES-GCM, PBKDF2)";
    }
    out.innerHTML = `address <b>${address}</b><br>public key ${hexOf(pub)}<br>storage: ${stored}`;
    msg.className = "msg"; msg.textContent = "Wallet created.";
    const uname = localStorage.getItem("arena-username");
    if (uname) {
      await fetch("/api/profile/link-wallet", { method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({ username: uname, address }) });
      await loadProfile();
      document.getElementById("profile").scrollIntoView({ behavior: "smooth" });
    } else {
      msg.textContent = "Wallet created. Create an account in Join to link it to your profile.";
    }
  } catch (e) { msg.className = "msg err"; msg.textContent = "Ed25519 WebCrypto unavailable in this browser: " + e.message; }
});
document.getElementById("wallet-sign").addEventListener("click", async () => {
  const msg = document.getElementById("wallet-msg"), out = document.getElementById("wallet-out");
  if (!walletPair) { msg.className = "msg err"; msg.textContent = "Create a wallet first."; return; }
  const data = new TextEncoder().encode("arena-protocol phase1");
  const sig = await crypto.subtle.sign({ name: "Ed25519" }, walletPair.privateKey, data);
  const ok = await crypto.subtle.verify({ name: "Ed25519" }, walletPair.publicKey, sig, data);
  out.innerHTML += `<br>signature ${hexOf(sig)}<br>verify <b>${ok}</b>`;
});

async function loadProfile() {
  const username = localStorage.getItem("arena-username");
  const panel = document.getElementById("profile-panel");
  if (!username) return;
  try {
    const p = await getJSON("/api/profile?username=" + encodeURIComponent(username));
    panel.innerHTML = `
      <div class="vs" style="justify-content:flex-start;gap:18px">
        <div class="avatar skill">${p.username.slice(0,2).toUpperCase()}</div>
        <div><div class="name" style="font-weight:900;font-size:20px">${p.username}</div>
        <div class="muted">${p.roles.join(" · ")}</div></div>
      </div>
      <div class="wallet-out">
        balance <b>${fmt(p.balanceTaarn)} tAARN</b> (test token)<br>
        wallet ${p.walletAddress ? "<b>" + p.walletAddress + "</b>" : "not linked — create one in Wallet above"}<br>
        competitors: ${p.competitors.length ? p.competitors.map(c => c.name + " (" + c.division + ")").join(", ") : "none yet"}<br>
        backing: ${p.backing.length ? p.backing.map(b => b.amount + " tAARN on " + b.competitor).join(", ") : "none yet"}
      </div>`;
    document.getElementById("balance").textContent = fmt(p.balanceTaarn) + " tAARN";
  } catch (e) {
    panel.innerHTML = `<p class="muted">${e.message}</p>`;
  }
}
loadProfile();

// Node / plugin / API connection checks + block height (header + footer)
async function loadStatus() {
  const bar = document.getElementById("statusbar");
  const foot = document.getElementById("footer-status");
  try {
    const s = await getJSON("/api/status");
    const dot = ok => ok ? "<b>●</b>" : '<span class="bad">●</span>';
    const text = `${dot(true)} API ok · ${dot(s.node.connected)} Canopy node ` +
      (s.node.connected ? `block <b>${s.node.height}</b>` : "offline") +
      ` · ${dot(s.plugin.connected)} Arena plugin ` +
      (s.plugin.connected ? "connected" : "offline") +
      ` · indexer height <b>${s.indexerHeight}</b> · tAARN test chain`;
    bar.innerHTML = text;
    if (foot) foot.innerHTML = "Arena Protocol · " + text;
  } catch (e) {
    bar.innerHTML = '<span class="bad">●</span> API unreachable';
    if (foot) foot.textContent = "Arena Protocol · API unreachable";
  }
}
loadStatus();
setInterval(loadStatus, 5000);

// Real backend wiring: auth + live prices
let authMode = "register";
document.querySelectorAll("#auth-form button").forEach(b =>
  b.addEventListener("click", () => authMode = b.dataset.mode));
document.getElementById("auth-form").addEventListener("submit", async e => {
  e.preventDefault();
  const f = new FormData(e.target), msg = e.target.querySelector(".msg");
  const r = await fetch("/api/auth/" + authMode, { method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ username: f.get("username"), password: f.get("password") }) });
  const data = await r.json();
  if (!r.ok) { msg.className = "msg err"; msg.textContent = data.error; return; }
  localStorage.setItem("arena-username", data.username);
  if (data.token) localStorage.setItem("arena-token", data.token);
  msg.className = "msg"; msg.textContent = authMode === "register"
    ? "Registered — 1,000 tAARN. Now create your wallet below." : "Logged in.";
  await loadProfile();
  document.getElementById("profile").scrollIntoView({ behavior: "smooth" });
});
async function loadPrices() {
  try {
    const p = await getJSON("/api/prices");
    const s = await getJSON("/api/status");
    document.getElementById("live-prices").innerHTML =
      `<div><strong>$${fmt(Math.round(p.BTC.medianUsd))}</strong><span>BTC median</span></div>` +
      `<div><strong>$${fmt(Math.round(p.ETH.medianUsd))}</strong><span>ETH median</span></div>` +
      `<div><strong>${s.node.connected ? s.node.height : "offline"}</strong><span>node block</span></div>`;
  } catch (e) { /* status bar already reports */ }
}
loadPrices();
setInterval(loadPrices, 30000);

// Verification: indexed on-chain txs + real Terminal data
async function loadVerification() {
  try {
    const d = await getJSON("/api/indexed-txs");
    const rows = d.txs.slice(-20).reverse().map(tx =>
      `block <b>${tx.height}</b> · ${tx.type} · ${tx.hash.slice(0,16)}… · from ${tx.sender.slice(0,12)}…`);
    document.getElementById("indexed-txs").innerHTML =
      `indexed height <b>${d.indexedHeight}</b> · ${d.txs.length} transactions<br>` +
      (rows.join("<br>") || "no transactions yet");
  } catch (e) { /* status bar reports */ }
}
loadVerification();
setInterval(loadVerification, 10000);

// Coding Sprint module
let codingChallenges = [], codingStart = null;
async function loadCoding() {
  codingChallenges = await getJSON("/api/coding/challenges");
  const sel = document.getElementById("coding-select");
  sel.innerHTML = codingChallenges.map(c => `<option value="${c.id}">${c.title}</option>`).join("");
  const show = () => {
    const c = codingChallenges.find(x => x.id === sel.value);
    document.getElementById("coding-prompt").textContent = c.prompt;
    document.getElementById("coding-code").value = c.starter;
    codingStart = null;
    document.getElementById("coding-timer").textContent = " starts on first keystroke";
  };
  sel.addEventListener("change", show);
  show();
}
document.getElementById("coding-code").addEventListener("input", () => {
  if (!codingStart) codingStart = Date.now();
});
document.getElementById("coding-submit").addEventListener("click", async () => {
  const msg = document.getElementById("coding-msg");
  const seconds = codingStart ? Math.round((Date.now() - codingStart) / 1000) : 0;
  const r = await fetch("/api/coding/submit", { method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ username: localStorage.getItem("arena-username") || "guest",
      challengeId: document.getElementById("coding-select").value,
      code: document.getElementById("coding-code").value, seconds }) });
  const d = await r.json();
  msg.className = "msg" + (d.allPassed ? "" : " err");
  msg.textContent = `${d.passed}/${d.total} tests passed · score ${d.score} · ${seconds}s`;
});
loadCoding();

// On-chain browser actions
async function chainAction(fn) {
  const msg = document.getElementById("chain-msg");
  msg.className = "msg"; msg.textContent = "signing…"; console.log("chain action start");
  try {
    const r = await fn(document.getElementById("chain-password").value);
    msg.textContent = "submitted tx " + String(r.hash).slice(0, 24) + "… check Verification";
  } catch (e) { msg.className = "msg err"; msg.textContent = "Error: " + e.message; console.error(e); }
}
document.getElementById("chain-faucet").addEventListener("click", async () => {
  const msg = document.getElementById("chain-msg");
  const saved = JSON.parse(localStorage.getItem("arena-wallet") || "null");
  if (!saved) { msg.className = "msg err"; msg.textContent = "Create a wallet first (Wallet section)."; return; }
  msg.className = "msg"; msg.textContent = "claiming 50 tAARN to " + saved.address.slice(0, 12) + "…";
  try {
    const r = await fetch("/api/faucet/claim", { method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({ address: saved.address, amount: 50000000 }) });
    const d = await r.json();
    msg.textContent = r.ok ? "claimed! tx " + String(d).slice(0, 24) + "… balance lands next block, see Verification"
      : "Error: " + (d.error || JSON.stringify(d));
    if (!r.ok) msg.className = "msg err";
  } catch (e) { msg.className = "msg err"; msg.textContent = "Error: " + e.message; }
});
document.getElementById("chain-register").addEventListener("click", () =>
  chainAction(pw => window.arenaChain.register(pw,
    document.getElementById("chain-name").value,
    document.getElementById("chain-division").value)));

// --- Page router: landing -> auth -> profile/app pages ---
const PAGES = ["battles","directory","leaderboard","join","forecast","wallet","chain-actions","profile","coding","verification","terminal"];
function showPage(page) {
  const landing = document.getElementById("landing");
  const auth = document.getElementById("auth");
  const hero = document.querySelector(".app-hero");
  landing.style.display = page === "home" ? "" : "none";
  auth.style.display = page === "auth" ? "" : "none";
  if (hero) hero.style.display = page === "battles" ? "" : "none";
  PAGES.forEach(id => {
    const el = document.getElementById(id);
    if (el) el.style.display = id === page ? "" : "none";
  });
  document.querySelectorAll("nav a").forEach(a =>
    a.classList.toggle("active", a.getAttribute("href") === "#" + page));
  document.getElementById("logout").style.display =
    localStorage.getItem("arena-username") ? "" : "none";
  window.scrollTo({top: 0, behavior: "smooth"});
  if (page === "profile") loadProfile();
}
document.querySelectorAll("nav a").forEach(a =>
  a.addEventListener("click", e => {
    e.preventDefault();
    showPage(a.getAttribute("href").slice(1));
  }));
document.querySelectorAll("[data-goto]").forEach(b =>
  b.addEventListener("click", () => showPage(b.dataset.goto)));
document.getElementById("logout").addEventListener("click", () => {
  localStorage.removeItem("arena-username");
  localStorage.removeItem("arena-token");
  showPage("home");
});
// After register/login -> profile page
const _origAuth = document.getElementById("auth-form");
if (_origAuth) _origAuth.addEventListener("submit", () => {
  setTimeout(() => {
    if (localStorage.getItem("arena-username")) showPage("profile");
  }, 600);
});
// Start: signed-in users land on profile, new users on landing
showPage(localStorage.getItem("arena-username") ? "profile" : "home");
