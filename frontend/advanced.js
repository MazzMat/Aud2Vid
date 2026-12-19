"use strict";
// Modalità Avanzata: elenco degli audio, forma d'onda, ascolto, tagli e modelli.

// ---------- Elenco ----------
const endOf = k => k.end ?? k.duration;
const kept = k => endOf(k) - k.start;
const trimmed = k => k.start > 0 || k.end !== null;
const edited = () => tracks.length > 1 || tracks.some(trimmed);
const total = () => tracks.reduce((s, k) => s + kept(k), 0);
const clock10 = sec => { const d = Math.round(sec * 10); return clock(Math.floor(d / 10)) + "." + d % 10; };
let nextId = 1;

async function openTrack(path) {
  const info = await api.ProbeAudio(path);
  return { ...info, id: `${Date.now()}-${nextId++}`, start: 0, end: null, peaks: null, cursor: 0, view: null, done: 0 };
}

async function tracksChanged() {
  if (!tracks.includes(selected)) selected = tracks[0] || null;
  await updateOutput();
  lastVideo = "";
  renderTracks(); render(); idle();
  analyzePending();
  if (S.advanced) fitWindow();
}

async function replaceAudio(path) {
  if (busy) return;
  if (edited() && !await ask(t("Sostituire le registrazioni?"), t("Gli audio uniti e i tagli fatti in Avanzata andranno persi."), t("Sostituisci"))) return;
  const k = await openTrack(path); // se non si apre, restano quelli di prima
  stopPlay();
  for (const old of tracks) api.Release(old.id);
  tracks = [k]; selected = k; outputConfirmed = false;
  await tracksChanged();
}

async function addAudio(paths) {
  if (busy || !paths || !paths.length) return;
  const name = p => p.split(/[\\/]/).pop();
  const errors = [];
  for (const p of [...paths].sort((a, b) => name(a).localeCompare(name(b), lang, { numeric: true })))
    try { tracks.push(await openTrack(p)); } catch (e) { errors.push(`${name(p)}: ${errorText(e)}`); }
  await tracksChanged();
  if (errors.length) status(errors.join(" · "), true);
}

function removeTrack(k) {
  stopPlay();
  const i = tracks.indexOf(k);
  tracks.splice(i, 1);
  api.Release(k.id);
  if (selected === k) selected = tracks[i] || tracks[i - 1] || null;
  return guard(tracksChanged);
}

function moveTrack(k, to) {
  const from = tracks.indexOf(k);
  if (to < 0 || to >= tracks.length || to === from) return;
  stopPlay();
  tracks.splice(from, 1);
  tracks.splice(to, 0, k);
  guard(tracksChanged);
}

function select(k) {
  if (selected === k) return;
  selected = k;
  renderTracks(); render();
}

let analyzing = false;
async function analyzePending() {
  if (analyzing) return;
  analyzing = true;
  try {
    for (let k; S.advanced && (k = tracks.find(x => !x.peaks));) {
      try {
        const duration = await api.Analyze(k.id, k.path);
        const r = await fetch("/onda/" + k.id);
        if (!r.ok) throw new Error(t("Preparo la forma d'onda…"));
        k.peaks = new Uint8Array(await r.arrayBuffer());
        k.duration = duration;
        k.top = Math.max(8, k.peaks.reduce((m, x) => x > m ? x : m, 0));
        k.view = { from: 0, to: duration };
      } catch (e) {
        if (!tracks.includes(k)) continue; // tolto durante l'analisi
        await removeTrack(k);
        status(`${k.name}: ${errorText(e)}`, true);
        continue;
      }
      if (tracks.includes(k)) { renderTracks(); render(); }
    }
  } finally { analyzing = false; }
}

function el(tag, props, ...children) {
  const e = Object.assign(document.createElement(tag), props);
  e.append(...children);
  return e;
}

function renderTracks() {
  const items = [];
  tracks.forEach((k, i) => {
    const grip = el("span", { className: "grip", textContent: "≡", title: t("Riordina") });
    grip.onpointerdown = e => startDrag(e, k);
    const btn = (text, label, fn, disabled) => {
      const b = el("button", { className: "small", textContent: text, title: label, onclick: fn });
      b.setAttribute("aria-label", label);
      b.dataset.off = disabled ? "1" : "";
      return b;
    };
    const name = el("button", { className: "name", textContent: `${i + 1}. ${k.name}`, title: k.path, onclick: () => { stopPlay(); select(k); } });
    if (k === selected) name.setAttribute("aria-current", "true");
    const join = [];
    if (i < tracks.length - 1) {
      const b = el("button", { className: "link small", textContent: "▶ " + t("Passaggio"), title: t("Ascolta il passaggio alla registrazione successiva"), onclick: () => playJoin(i) });
      b.dataset.join = i;
      join.push(b);
    }
    items.push(el("li", { className: "track" + (k === selected ? " selected" : "") + (k === dragged ? " dragging" : "") },
      grip, name, ...join, el("span", { className: "time" }),
      btn("↑", t("Sposta su"), () => moveTrack(k, i - 1), i === 0),
      btn("↓", t("Sposta giù"), () => moveTrack(k, i + 1), i === tracks.length - 1),
      btn("✕", t("Togli {0}", k.name), () => removeTrack(k))));
  });
  $("tracks").replaceChildren(...items);
}

let dragged = null;
function startDrag(e, k) {
  if (busy) return;
  e.preventDefault();
  dragged = k;
  const before = tracks.slice();
  stopPlay(); renderTracks(); render();
  const move = ev => {
    const rows = [...document.querySelectorAll(".track")];
    let to = rows.findIndex(r => { const b = r.getBoundingClientRect(); return ev.clientY < b.top + b.height / 2; });
    const from = tracks.indexOf(k);
    if (to < 0) to = rows.length;
    if (to > from) to--;
    if (to !== from) { tracks.splice(from, 1); tracks.splice(to, 0, k); renderTracks(); render(); }
  };
  const up = () => {
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
    window.removeEventListener("pointercancel", up);
    dragged = null;
    if (before.some((x, i) => x !== tracks[i])) guard(tracksChanged); else { renderTracks(); render(); }
  };
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
  window.addEventListener("pointercancel", up);
}

// Riquadro della Base, elenco dell'Avanzata e destinazione.
function renderAudio() {
  document.body.classList.toggle("advanced", S.advanced);
  $("audioBox").hidden = S.advanced;
  $("tracksBox").hidden = $("templateBox").hidden = !S.advanced;
  $("modeBase").setAttribute("aria-pressed", !S.advanced);
  $("modeAdvanced").setAttribute("aria-pressed", S.advanced);
  $("toAdvanced").hidden = !edited();
  const k = tracks[0];
  if (!k) {
    $("audioName").textContent = t("Nessun file scelto");
    $("audioMeta").textContent = t("Scegli un file o trascinalo qui");
  } else if (edited()) {
    $("audioName").textContent = tracks.length > 1 ? t("{0} audio uniti", tracks.length) : k.name;
    $("audioMeta").textContent = [clock(total()), tracks.some(trimmed) && t("tagli attivi")].filter(Boolean).join(" · ");
  } else {
    $("audioName").textContent = k.name;
    $("audioMeta").textContent = [k.duration ? clock(k.duration) : t("durata non indicata"), k.codec.toUpperCase(), khz(k.sampleRate), k.channels === 1 ? "mono" : k.channels === 2 ? "stereo" : t("{0} canali", k.channels)].join(" · ");
  }
  $("output").textContent = $("output").title = k ? output : t("Prima scegli la registrazione");
  $("output").classList.toggle("muted", !k);
  $("tracksEmpty").hidden = !!k;
  $("tracksTotal").textContent = k ? t("Totale {0}", clock(total())) : "";
  document.querySelectorAll(".track .time").forEach((e, i) => {
    const x = tracks[i];
    e.textContent = trimmed(x) ? t("{0} di {1}", clock(kept(x)), clock(x.duration)) : clock(x.duration);
  });
  renderTemplates();
}

function setMode(advanced) {
  stopPlay();
  S.advanced = advanced;
  renderTracks(); changed(); idle();
  analyzePending();
  fitWindow();
}

// Allunga la finestra se il contenuto non ci sta e lo schermo lo permette.
let fitting = null;
function fitWindow() {
  // Una richiesta alla volta: la misura vale solo a finestra già ridimensionata.
  fitting = (fitting || Promise.resolve()).then(growWindow).catch(() => {});
  return fitting;
}
async function growWindow() {
  const main = document.querySelector("main"), missing = main.scrollHeight - main.clientHeight;
  if (missing <= 0) return;
  const size = await window.runtime.WindowGetSize(), max = screen.availHeight;
  const h = Math.min(max, size.h + missing);
  if (h <= size.h) return;
  window.runtime.WindowSetSize(size.w, h);
  const pos = await window.runtime.WindowGetPosition();
  if (pos.y + h > max) window.runtime.WindowSetPosition(pos.x, Math.max(0, max - h));
  await new Promise(r => setTimeout(r, 250));
}

// ---------- Forma d'onda ----------
const MIN_KEEP = 0.1, MIN_VIEW = 2;

function renderEditor() {
  const k = selected, ready = !!(k && k.peaks);
  $("editor").hidden = !k;
  for (const b of document.querySelectorAll("#tracks [data-off='1']")) b.disabled = true;
  for (const b of document.querySelectorAll("#tracks [data-join]")) b.disabled = busy || !tracks[+b.dataset.join].peaks || !tracks[+b.dataset.join + 1].peaks;
  if (!k || !S.advanced) return;
  $("editorName").textContent = k.name;
  $("waveWait").textContent = ready ? "" : k.done ? t("Preparo la forma d'onda… {0}", k.duration ? Math.min(99, Math.floor(k.done / k.duration * 100)) + "%" : clock(k.done)) : t("Preparo la forma d'onda…");
  for (const id of ["play", "startHere", "endHere", "clearCuts", "zoomIn", "zoomOut", "zoomAll", "startTime", "endTime", "scroll"]) $(id).disabled = busy || !ready;
  for (const id of ["shadeStart", "shadeEnd", "handleStart", "handleEnd", "cursor"]) $(id).hidden = !ready;
  $("play").textContent = t(playing ? "Pausa" : "Ascolta");
  $("clearCuts").hidden = !trimmed(k);
  if (document.activeElement !== $("startTime")) $("startTime").value = clock10(k.start);
  if (document.activeElement !== $("endTime")) $("endTime").value = clock10(endOf(k));
  drawWave(); placeMarks();
}

function drawWave() {
  const c = $("waveCanvas"), k = selected, dpr = window.devicePixelRatio || 1;
  const W = c.width = Math.max(1, Math.round(c.clientWidth * dpr)), H = c.height = Math.max(1, Math.round(c.clientHeight * dpr));
  if (!k || !k.peaks) return;
  const ctx = c.getContext("2d"), n = k.peaks.length, per = n / k.duration;
  const a = k.view.from * per, step = (k.view.to - k.view.from) * per / W;
  ctx.fillStyle = "#5b7fb8";
  for (let x = 0; x < W; x++) {
    let m = 0;
    const i0 = Math.floor(a + x * step), i1 = Math.min(n, Math.max(i0 + 1, Math.floor(a + (x + 1) * step)));
    for (let i = i0; i < i1; i++) if (k.peaks[i] > m) m = k.peaks[i];
    const h = Math.max(dpr, m / k.top * H * .92);
    ctx.fillRect(x, (H - h) / 2, 1, h);
  }
}

function placeMarks() {
  const k = selected;
  if (!k || !k.peaks) return;
  const { from, to } = k.view, pos = s => (s - from) / (to - from) * 100;
  const clamp = p => Math.max(0, Math.min(100, p));
  const s = pos(k.start), e = pos(endOf(k)), c = pos(k.cursor);
  $("shadeStart").style.cssText = `left:0;width:${clamp(s)}%`;
  $("shadeEnd").style.cssText = `right:0;width:${clamp(100 - e)}%`;
  const put = (id, p) => { $(id).style.left = p + "%"; $(id).hidden = p < -.01 || p > 100.01; };
  put("handleStart", s); put("handleEnd", e); put("cursor", c);
  $("position").textContent = clock10(k.cursor);
  const free = k.duration - (to - from);
  $("scroll").hidden = free < .01;
  $("scroll").value = free > 0 ? from / free * 1000 : 0;
}

function setView(k, from, size) {
  size = Math.min(k.duration, Math.max(Math.min(MIN_VIEW, k.duration), size));
  from = Math.max(0, Math.min(k.duration - size, from));
  k.view = { from, to: from + size };
  drawWave(); placeMarks();
}
function zoom(factor, center) {
  const k = selected, size = k.view.to - k.view.from;
  center ??= k.cursor >= k.view.from && k.cursor <= k.view.to ? k.cursor : (k.view.from + k.view.to) / 2;
  const next = Math.min(k.duration, Math.max(Math.min(MIN_VIEW, k.duration), size * factor));
  setView(k, center - (center - k.view.from) * next / size, next);
}
function reveal(k, sec) {
  const size = k.view.to - k.view.from;
  if (sec < k.view.from || sec > k.view.to) setView(k, sec - size / 2, size);
}

// Restituisce false se i tagli non lascerebbero audio.
function setCut(k, which, sec) {
  sec = Math.max(0, Math.min(k.duration, sec));
  if (which === "start") {
    if (sec > endOf(k) - MIN_KEEP) return false;
    k.start = sec < .05 ? 0 : sec;
  } else {
    if (sec < k.start + MIN_KEEP) return false;
    k.end = sec > k.duration - .05 ? null : sec;
  }
  return true;
}

function parseTime(text) {
  const parts = text.trim().replace(",", ".").split(":");
  if (parts.length > 3 || !parts.every((p, i) => i === parts.length - 1 ? /^\d+(\.\d+)?$/.test(p) : /^\d+$/.test(p))) return NaN;
  return parts.reduce((s, p) => s * 60 + Number(p), 0);
}

function setupWave() {
  const w = $("wave");
  const at = e => { const b = w.getBoundingClientRect(), v = selected.view; return v.from + Math.max(0, Math.min(1, (e.clientX - b.left) / b.width)) * (v.to - v.from); };
  let drag = null;
  const near = e => {
    const b = w.getBoundingClientRect(), v = selected.view, px = s => b.left + (s - v.from) / (v.to - v.from) * b.width;
    const ds = Math.abs(e.clientX - px(selected.start) - 4), de = Math.abs(e.clientX - px(endOf(selected)) + 4);
    return Math.min(ds, de) > 11 ? null : ds <= de ? "start" : "end";
  };
  w.onpointerdown = e => {
    if (busy || !selected || !selected.peaks || e.button) return;
    w.setPointerCapture(e.pointerId);
    stopPlay();
    drag = near(e) || "cursor";
    if (drag === "cursor") { selected.cursor = at(e); placeMarks(); }
  };
  w.onpointermove = e => {
    if (!selected || !selected.peaks || busy) return;
    if (!drag) { w.style.cursor = near(e) ? "ew-resize" : "text"; return; }
    if (drag === "cursor") { selected.cursor = at(e); placeMarks(); return; }
    const k = selected, sec = at(e);
    if (!setCut(k, drag, sec)) setCut(k, drag, drag === "start" ? endOf(k) - MIN_KEEP : k.start + MIN_KEEP);
    k.cursor = drag === "start" ? k.start : endOf(k);
    render();
  };
  w.onpointerup = w.onpointercancel = () => drag = null;
  w.addEventListener("wheel", e => {
    if (!selected || !selected.peaks || busy) return;
    const k = selected, size = k.view.to - k.view.from;
    if (e.ctrlKey || e.metaKey) { e.preventDefault(); zoom(Math.exp(e.deltaY * .01), at(e)); }
    else if (Math.abs(e.deltaX) > Math.abs(e.deltaY)) { e.preventDefault(); setView(k, k.view.from + e.deltaX / w.clientWidth * size, size); }
  }, { passive: false });
  $("scroll").oninput = e => { const k = selected, size = k.view.to - k.view.from; setView(k, e.target.value / 1000 * (k.duration - size), size); };
  $("zoomIn").onclick = () => zoom(1 / 2.5);
  $("zoomOut").onclick = () => zoom(2.5);
  $("zoomAll").onclick = () => setView(selected, 0, selected.duration);
  const cut = (which, sec) => {
    if (!setCut(selected, which, sec)) return status(() => t("L'inizio deve venire prima della fine."), true);
    if (which === "start" && !playing) selected.cursor = selected.start;
    render(); idle();
  };
  $("startHere").onclick = () => cut("start", selected.cursor);
  $("endHere").onclick = () => { stopPlay(); cut("end", selected.cursor); };
  $("clearCuts").onclick = () => { selected.start = 0; selected.end = null; render(); idle(); };
  for (const [id, which] of [["startTime", "start"], ["endTime", "end"]]) {
    const i = $(id);
    i.onfocus = () => reveal(selected, which === "start" ? selected.start : endOf(selected));
    i.onchange = () => {
      const k = selected, sec = parseTime(i.value);
      if (isNaN(sec)) status(() => t("L'orario deve essere come 1:02:30."), true);
      else { cut(which, sec); reveal(k, which === "start" ? k.start : endOf(k)); }
      i.value = clock10(which === "start" ? k.start : endOf(k));
    };
    i.onkeydown = e => { if (e.key === "Enter") i.blur(); };
  }
  new ResizeObserver(() => { if (S.advanced) { drawWave(); placeMarks(); } }).observe(w);
}

// ---------- Ascolto ----------
// L'audio arriva a blocchi dalla copia temporanea: così funziona con ogni
// formato e su ogni sistema, senza dipendere dai codec del browser integrato.
const RATE = 16000, BLOCK = 4 * RATE;
let audioCtx = null, playing = null;

function stopPlay() {
  if (!playing) return;
  for (const n of playing.nodes) try { n.stop(); } catch { /* già finito */ }
  playing = null;
  renderEditor();
}

async function playParts(parts) {
  stopPlay();
  const me = playing = { nodes: [], blocks: [], end: 0 };
  renderEditor();
  try {
    audioCtx ||= new AudioContext({ sampleRate: RATE });
    await audioCtx.resume();
    let at = 0;
    for (const p of parts) {
      let pos = Math.round(p.from * RATE);
      const to = Math.round(p.to * RATE);
      while (pos < to) {
        while (playing === me && at - audioCtx.currentTime > 10) await new Promise(r => setTimeout(r, 250));
        if (playing !== me) return;
        const r = await fetch(`/ascolto/${p.track.id}?da=${pos}&n=${Math.min(BLOCK, to - pos)}`);
        if (r.status === 404) break; // fine del file
        const pcm = new Int16Array(await r.arrayBuffer());
        if (playing !== me) return;
        const buf = audioCtx.createBuffer(1, pcm.length, RATE), ch = buf.getChannelData(0);
        for (let i = 0; i < pcm.length; i++) ch[i] = pcm[i] / 32768;
        const node = audioCtx.createBufferSource();
        node.buffer = buf; node.connect(audioCtx.destination);
        if (at < audioCtx.currentTime + .02) at = audioCtx.currentTime + .08;
        node.start(at);
        me.nodes.push(node);
        node.onended = () => me.nodes.splice(me.nodes.indexOf(node), 1);
        me.blocks.push({ at, track: p.track, from: pos / RATE });
        if (me.blocks.length === 1) requestAnimationFrame(() => follow(me));
        at += buf.duration; pos += pcm.length;
      }
    }
    me.end = at;
    if (!me.blocks.length) stopPlay();
  } catch (e) { if (playing === me) stopPlay(); throw e; }
}

function follow(me) {
  if (playing !== me) return;
  const now = audioCtx.currentTime;
  while (me.blocks.length > 1 && me.blocks[1].at <= now) me.blocks.shift();
  const b = me.blocks[0];
  if (now >= b.at) {
    const k = b.track;
    k.cursor = Math.min(k.duration, b.from + (me.end && now > me.end ? me.end : now) - b.at);
    if (selected !== k) select(k);
    if (k.cursor > k.view.to || k.cursor < k.view.from) setView(k, k.cursor, k.view.to - k.view.from);
    placeMarks();
  }
  if (me.end && now >= me.end) return stopPlay();
  requestAnimationFrame(() => follow(me));
}

function togglePlay() {
  if (playing) return stopPlay();
  const k = selected;
  if (!k || !k.peaks || busy) return;
  if (k.cursor > k.duration - .05) k.cursor = k.start;
  // Dentro la parte tenuta ci si ferma alla fine scelta; oltre, si sente anche
  // la parte tagliata, utile per decidere dove spostare il taglio.
  const from = Math.abs(k.cursor - endOf(k)) < .05 ? k.start : k.cursor;
  return playParts([{ track: k, from, to: from < endOf(k) ? endOf(k) : k.duration }]);
}

function playJoin(i) {
  const a = tracks[i], b = tracks[i + 1];
  return guard(() => playParts([
    { track: a, from: Math.max(a.start, endOf(a) - 4), to: endOf(a) },
    { track: b, from: b.start, to: Math.min(endOf(b), b.start + 4) },
  ]));
}

// ---------- Modelli ----------
const lookOf = x => {
  const { title, subtitle, ...background } = x.background;
  return structuredClone({ video: x.video, audio: x.audio, background });
};
const sameLook = (a, b) => ["video", "audio", "background"].every(p =>
  Object.keys(a[p]).every(f => a[p][f] === b[p][f]));

function currentTemplate() {
  const now = lookOf(S);
  const i = S.templates.findIndex(m => sameLook(now, m));
  return i >= 0 ? String(i) : sameLook(now, DEFAULTS) ? "default" : "";
}

function renderTemplates() {
  const cur = currentTemplate(), sel = $("template");
  const options = [new Option(t("Predefinito"), "default"), ...S.templates.map((m, i) => new Option(m.name, String(i)))];
  if (!cur) options.unshift(new Option(t("Personalizzato (non salvato)"), ""));
  sel.replaceChildren(...options);
  sel.value = cur;
  $("deleteTemplate").hidden = cur === "" || cur === "default";
}

async function useTemplate(value) {
  if (!currentTemplate() && !await ask(t("Cambiare modello?"), t("Le impostazioni attuali non sono salvate in un modello e andranno perse."), t("Usa il modello"))) return renderTemplates();
  const look = lookOf(value === "default" ? DEFAULTS : S.templates[+value]);
  const { title, subtitle } = S.background;
  const image = await loadImage(look.background.image), logo = await loadImage(look.background.logo);
  images.image = image; images.logo = logo;
  S.video = look.video; S.audio = look.audio;
  S.background = { ...look.background, title, subtitle };
  changed(); idle();
}

async function saveTemplate() {
  const d = $("nameDialog"), input = d.querySelector("input"), cur = currentTemplate();
  input.value = cur && cur !== "default" ? S.templates[+cur].name : "";
  d.returnValue = "";
  d.showModal(); input.select();
  await new Promise(r => d.addEventListener("close", r, { once: true }));
  const name = input.value.trim();
  if (d.returnValue !== "ok" || !name) return;
  const same = (a, b) => a.toLowerCase() === b.toLowerCase();
  if (same(name, "Predefinito") || same(name, "Default")) return status(() => t("Questo nome è riservato: scegline un altro."), true);
  const look = { name, ...lookOf(S) };
  look.background.title = look.background.subtitle = "";
  const i = S.templates.findIndex(m => same(m.name, name));
  if (i >= 0) {
    if (!await ask(t("Esiste già un modello con questo nome"), S.templates[i].name, t("Sostituisci"))) return;
    S.templates[i] = look;
  } else S.templates.push(look);
  S.templates.sort((a, b) => a.name.localeCompare(b.name, lang, { numeric: true }));
  changed(); idle();
}

async function deleteTemplate() {
  const i = +$("template").value;
  if (!await ask(t("Eliminare il modello?"), S.templates[i].name, t("Elimina"))) return;
  S.templates.splice(i, 1);
  changed();
}

function setupAdvanced() {
  setupWave();
  $("modeBase").onclick = () => setMode(false);
  $("modeAdvanced").onclick = $("toAdvanced").onclick = () => setMode(true);
  $("addAudio").onclick = () => guard(async () => addAudio(await api.ChooseAudio(true)));
  $("play").onclick = () => guard(togglePlay);
  $("template").onchange = e => guard(() => useTemplate(e.target.value));
  $("saveTemplate").onclick = () => guard(saveTemplate);
  $("deleteTemplate").onclick = () => guard(deleteTemplate);
  $("nameDialog").querySelector("input").onkeydown = e => { if (e.key === "Enter") { e.preventDefault(); $("nameDialog").close("ok"); } };
  document.addEventListener("keydown", e => {
    if (e.code !== "Space" || !S.advanced || document.querySelector("dialog[open]") || /^(INPUT|SELECT|BUTTON)$/.test(e.target.tagName)) return;
    e.preventDefault();
    guard(togglePlay);
  });
  window.runtime.EventsOn("analysis", p => {
    const k = tracks.find(x => x.id === p.id);
    if (!k || k.peaks) return;
    k.done = p.seconds;
    if (k === selected) renderEditor();
  });
}
