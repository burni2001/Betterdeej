package deej

// settingsPageHTML is the single-page settings UI (no external resources, no template literals: it lives in a Go raw string)
const settingsPageHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Betterdeej settings</title>
<style>
:root { color-scheme: light dark; --bg:#f6f7f9; --card:#fff; --fg:#1b1f24; --muted:#667085; --line:#d9dde3; --accent:#2f6fed; --danger:#c62828; --ok:#2e7d32; }
@media (prefers-color-scheme: dark) { :root { --bg:#14171b; --card:#1d2127; --fg:#e6e8eb; --muted:#9aa3ae; --line:#323944; --accent:#6c9bff; --danger:#ef6b6b; --ok:#6fcf74; } }
* { box-sizing: border-box; }
body { margin:0; font:15px/1.45 system-ui,"Segoe UI",sans-serif; background:var(--bg); color:var(--fg); }
main { max-width:760px; margin:0 auto; padding:24px 16px 96px; }
h1 { font-size:22px; margin:0 0 4px; }
.sub { color:var(--muted); margin:0 0 20px; }
section { background:var(--card); border:1px solid var(--line); border-radius:10px; padding:16px 18px; margin-bottom:16px; }
h2 { font-size:16px; margin:0 0 12px; }
label { display:block; font-weight:600; margin:12px 0 4px; }
.hint { color:var(--muted); font-size:13px; font-weight:400; margin:2px 0 6px; }
input[type=text], input[type=number], select, textarea { width:100%; padding:7px 9px; border:1px solid var(--line); border-radius:6px; background:transparent; color:inherit; font:inherit; }
textarea { min-height:86px; font-family:ui-monospace,Consolas,monospace; font-size:13px; }
.row { display:flex; gap:8px; align-items:center; margin-bottom:8px; }
.row .idx { width:64px; flex:none; }
.row .tg { flex:1; }
.grid { display:grid; grid-template-columns:1fr 1fr; gap:12px; }
.check { display:flex; gap:8px; align-items:center; font-weight:600; margin-top:12px; }
button { font:inherit; padding:7px 14px; border-radius:6px; border:1px solid var(--line); background:transparent; color:inherit; cursor:pointer; }
button.primary { background:var(--accent); border-color:var(--accent); color:#fff; font-weight:600; }
button.x { color:var(--danger); padding:7px 10px; }
.bar { position:fixed; left:0; right:0; bottom:0; background:var(--card); border-top:1px solid var(--line); padding:12px 16px; }
.bar div { max-width:760px; margin:0 auto; display:flex; gap:12px; align-items:center; }
#status { flex:1; font-size:14px; }
.ok { color:var(--ok); } .err { color:var(--danger); }
footer { color:var(--muted); font-size:13px; text-align:center; margin-top:8px; }
</style>
</head>
<body>
<main>
  <h1>Betterdeej settings</h1>
  <p class="sub">Changes are written to config.yaml and applied live. Comments in the file are kept.</p>

  <section>
    <h2>Sliders</h2>
    <p class="hint">One row per slider (indexes start at 0). Separate several targets with commas, e.g. <code>chrome.exe, firefox.exe</code>. Special targets: master, mic, system, deej.current, deej.unmapped, deej.games.</p>
    <div id="sliders"></div>
    <button id="addSlider" type="button">+ Add slider</button>
    <label class="check"><input type="checkbox" id="invert"> Invert sliders (top is 0%)</label>
  </section>

  <section>
    <h2>Hardware</h2>
    <div class="grid">
      <div><label for="com">COM port</label><input type="text" id="com" list="comList" spellcheck="false"></div>
      <div><label for="baud">Baud rate</label><input type="number" id="baud" min="1"></div>
    </div>
    <label for="noise">Noise reduction</label>
    <select id="noise"><option value="low">low (excellent hardware)</option><option value="default">default</option><option value="high">high (noisy hardware)</option></select>
  </section>

  <section>
    <h2>Game detection for deej.games</h2>
    <p class="hint">You can use 'deej.games' to control all games. Matching is case-insensitive substring matching, one entry per line.</p>
    <label for="gPaths">Executable paths that identify a game</label>
    <textarea id="gPaths" spellcheck="false"></textarea>
    <label for="gExclude">Processes that are never identified as games</label>
    <textarea id="gExclude" spellcheck="false"></textarea>
    <label for="gDevices">List of all output devices that will be detected as games</label>
    <textarea id="gDevices" spellcheck="false"></textarea>
  </section>

  <section>
    <h2>Audio routing</h2>
    <p class="hint">You can route game audio to a specific output device. Pick one from the list or type part of its name.</p>
    <label for="routeTarget">Route games to output device</label>
    <input type="text" id="routeTarget" list="deviceList" spellcheck="false">
  </section>

  <footer>Created by Börni (burni2001)</footer>
</main>

<datalist id="comList"></datalist>
<datalist id="deviceList"></datalist>
<datalist id="targetList"></datalist>

<div class="bar"><div>
  <span id="status"></span>
  <button id="reload" type="button">Reload</button>
  <button id="save" type="button" class="primary">Save</button>
</div></div>

<script>
(function () {
  var $ = function (id) { return document.getElementById(id); };
  var statusEl = $("status");

  function setStatus(text, cls) { statusEl.textContent = text; statusEl.className = cls || ""; }
  function lines(text) { return text.split("\n").map(function (s) { return s.trim(); }).filter(Boolean); }
  function fillList(id, values) {
    var el = $(id); el.textContent = "";
    values.forEach(function (v) { var o = document.createElement("option"); o.value = v; el.appendChild(o); });
  }

  function addSliderRow(index, targets) {
    var row = document.createElement("div"); row.className = "row";
    var idx = document.createElement("input"); idx.type = "number"; idx.min = "0"; idx.className = "idx"; idx.value = index; idx.title = "Slider index";
    var tg = document.createElement("input"); tg.type = "text"; tg.className = "tg"; tg.value = targets.join(", "); tg.setAttribute("list", "targetList"); tg.spellcheck = false;
    var rm = document.createElement("button"); rm.type = "button"; rm.className = "x"; rm.textContent = "✕"; rm.title = "Remove slider";
    rm.onclick = function () { row.remove(); };
    row.appendChild(idx); row.appendChild(tg); row.appendChild(rm);
    $("sliders").appendChild(row);
  }

  function render(cfg) {
    $("sliders").textContent = "";
    Object.keys(cfg.slider_mapping || {}).sort(function (a, b) { return a - b; }).forEach(function (k) { addSliderRow(k, cfg.slider_mapping[k]); });
    $("invert").checked = !!cfg.invert_sliders;
    $("com").value = cfg.com_port || "";
    $("baud").value = cfg.baud_rate || 9600;
    $("noise").value = cfg.noise_reduction || "default";
    $("routeTarget").value = cfg.route_target_device || "";
    $("gDevices").value = (cfg.game_devices || []).join("\n");
    $("gPaths").value = (cfg.game_paths || []).join("\n");
    $("gExclude").value = (cfg.game_exclude || []).join("\n");
  }

  function collect() {
    var mapping = {}, seen = {}, error = null;
    Array.prototype.forEach.call($("sliders").children, function (row) {
      var i = row.children[0].value.trim();
      var targets = row.children[1].value.split(",").map(function (s) { return s.trim(); }).filter(Boolean);
      if (i === "" && !targets.length) { return; }
      if (seen[i]) { error = "Slider " + i + " is listed twice."; }
      seen[i] = true;
      mapping[i] = targets;
    });
    if (error) { throw new Error(error); }
    return {
      slider_mapping: mapping,
      invert_sliders: $("invert").checked,
      com_port: $("com").value,
      baud_rate: parseInt($("baud").value, 10) || 0,
      noise_reduction: $("noise").value,
      route_target_device: $("routeTarget").value,
      game_devices: lines($("gDevices").value),
      game_paths: lines($("gPaths").value),
      game_exclude: lines($("gExclude").value)
    };
  }

  function load() {
    setStatus("Loading…");
    fetch("api/config").then(function (r) { return r.json(); }).then(function (cfg) { render(cfg); setStatus(""); })
      .catch(function (e) { setStatus("Could not load: " + e.message, "err"); });
  }

  $("addSlider").onclick = function () {
    var used = Array.prototype.map.call($("sliders").children, function (r) { return parseInt(r.children[0].value, 10); });
    var next = 0; while (used.indexOf(next) !== -1) { next++; }
    addSliderRow(next, []);
  };

  $("reload").onclick = load;

  $("save").onclick = function () {
    var body;
    try { body = collect(); } catch (e) { setStatus(e.message, "err"); return; }
    setStatus("Saving…");
    fetch("api/config", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) })
      .then(function (r) { return r.json().then(function (j) { return { ok: r.ok, body: j }; }); })
      .then(function (res) {
        if (res.ok) { setStatus("Saved. Changes are applied live.", "ok"); }
        else { setStatus(res.body.error || "Save failed", "err"); }
      })
      .catch(function (e) { setStatus("Save failed: " + e.message, "err"); });
  };

  fetch("api/hints").then(function (r) { return r.json(); }).then(function (h) {
    fillList("targetList", h.targets || []);
    fillList("deviceList", h.devices || []);
    fillList("comList", h.com_ports || []);
  });

  load();
})();
</script>
</body>
</html>
`
