"use strict";
const api = window.go.main.App;
const $ = id => document.getElementById(id);
let S, DEFAULTS;                 // impostazioni correnti e predefinite
let tracks = [], selected = null; // audio in ordine; in Base di norma uno solo
let output = "", outputConfirmed = false; // confermato dalla finestra "Salva"
let busy = false, lastVideo = "", toolError = "", startedAt = 0;
const images = { image: null, logo: null };

// ---------- Lingua: i testi italiani fanno da chiave per la traduzione ----------
let lang = "it";
const EN = {
  "Registrazione": "Recording",
  "Nessun file scelto": "No file chosen",
  "Scegli un file o trascinalo qui": "Choose a file or drop it here",
  "Scegli audio": "Choose audio",
  "Sfondo": "Background",
  "Immagine": "Image",
  "Scegli immagine": "Choose image",
  "Cambia immagine": "Change image",
  "Togli": "Remove",
  "Scritta + logo": "Text + logo",
  "Titolo": "Title",
  "Consiglio comunale": "City council",
  "Sottotitolo": "Subtitle",
  "Seduta del…": "Meeting of…",
  "Scegli logo": "Choose logo",
  "Cambia logo": "Change logo",
  "Colore scritta": "Text color",
  "Colore sfondo": "Background color",
  "Anteprima dello sfondo": "Background preview",
  "Modifica video": "Edit video",
  "Modifica audio": "Edit audio",
  "Salva in": "Save to",
  "Prima scegli la registrazione": "Choose the recording first",
  "Cambia": "Change",
  "Apri cartella": "Show in folder",
  "Annulla": "Cancel",
  "Crea video": "Create video",
  "Lingua": "Language",
  "Lingua automatica": "Automatic language",
  "Parametri video": "Video settings",
  "Parametri audio": "Audio settings",
  "Risoluzione": "Resolution",
  "Fotogrammi al secondo": "Frames per second",
  "Profilo H.264": "H.264 profile",
  "Bitrate sempre costante (CBR rigoroso)": "Always constant bitrate (strict CBR)",
  "Attivalo solo se il servizio a cui invii il video lo richiede: il file diventa più grande senza migliorare.": "Turn this on only if the service receiving the video requires it: the file gets larger with no gain in quality.",
  "Ripristina predefiniti": "Restore defaults",
  "Applica": "Apply",
  "Campionamento": "Sample rate",
  "Canali": "Channels",
  "Torna indietro": "Go back",
  "Ogni secondo": "Every second",
  "Ogni {0} secondi": "Every {0} seconds",
  "Non riesco ad aprire questa immagine.": "This image can't be opened.",
  "Impostazioni non salvate: {0}": "Settings not saved: {0}",
  " rigoroso": " strict",
  "keyframe ogni {0} s": "keyframe every {0} s",
  "Con questo sfondo e questa risoluzione l'immagine può risultare sgranata: prova almeno {0} kbps.": "With this background and resolution the picture may look blocky: try at least {0} kbps.",
  "durata non indicata": "unknown duration",
  "{0} canali": "{0} channels",
  "Scegli la registrazione da convertire.": "Choose the recording to convert.",
  "Attiva un'immagine o una scritta per lo sfondo.": "Turn on an image or text for the background.",
  "Scegli l'immagine di sfondo.": "Choose the background image.",
  "Scrivi un titolo o scegli un logo.": "Enter a title or choose a logo.",
  "Il titolo è quello del video precedente": "The title is the same as the previous video",
  "“{0}” è già stato usato per un'altra registrazione. Va bene anche per questa?": "“{0}” was already used for another recording. Is it right for this one too?",
  "Crea comunque": "Create anyway",
  "Il file esiste già": "The file already exists",
  "Sostituisci": "Replace",
  "Preparo la conversione…": "Preparing the conversion…",
  "Video creato: {0}": "Video created: {0}",
  "Conversione annullata. Nessun file è stato creato.": "Conversion canceled. No file was created.",
  "Annullo…": "Canceling…",
  " · mancano circa {0} secondi": " · about {0} s left",
  " · mancano circa {0} minuti": " · about {0} min left",
  "Modalità": "Mode",
  "Avanzata": "Advanced",
  "Modifica in Avanzata": "Edit in Advanced",
  "Registrazioni": "Recordings",
  "Aggiungi audio": "Add audio",
  "Aggiungi uno o più file, o trascinali qui. Verranno uniti in quest'ordine.": "Add one or more files, or drop them here. They will be joined in this order.",
  "Riduci zoom": "Zoom out",
  "Aumenta zoom": "Zoom in",
  "Tutto": "Fit",
  "Scorri la forma d'onda": "Scroll the waveform",
  "Ascolta": "Play",
  "Pausa": "Pause",
  "Inizio": "Start",
  "Fine": "End",
  "Inizia qui": "Start here",
  "Finisci qui": "End here",
  "Togli tagli": "Clear cuts",
  "Modello": "Template",
  "Salva come…": "Save as…",
  "Elimina": "Delete",
  "Salva modello": "Save template",
  "Nome": "Name",
  "Salva": "Save",
  "Il modello ricorda grafica e parametri, non il titolo e il sottotitolo.": "The template keeps the design and settings, not the title and subtitle.",
  "{0} audio uniti": "{0} joined recordings",
  "tagli attivi": "cuts applied",
  "Totale {0}": "Total {0}",
  "{0} di {1}": "{0} of {1}",
  "Sostituire le registrazioni?": "Replace the recordings?",
  "Gli audio uniti e i tagli fatti in Avanzata andranno persi.": "The joined recordings and the cuts made in Advanced will be lost.",
  "Preparo la forma d'onda…": "Preparing the waveform…",
  "Preparo la forma d'onda… {0}": "Preparing the waveform… {0}",
  "Riordina": "Reorder",
  "Sposta su": "Move up",
  "Sposta giù": "Move down",
  "Togli {0}": "Remove {0}",
  "Passaggio": "Transition",
  "Ascolta il passaggio alla registrazione successiva": "Play the transition to the next recording",
  "Predefinito": "Default",
  "Personalizzato (non salvato)": "Custom (not saved)",
  "Cambiare modello?": "Change template?",
  "Le impostazioni attuali non sono salvate in un modello e andranno perse.": "The current settings aren't saved in a template and will be lost.",
  "Usa il modello": "Use the template",
  "Esiste già un modello con questo nome": "A template with this name already exists",
  "Eliminare il modello?": "Delete the template?",
  "Questo nome è riservato: scegline un altro.": "This name is reserved: choose another one.",
  "L'orario deve essere come 1:02:30.": "The time must look like 1:02:30.",
  "L'inizio deve venire prima della fine.": "The start must come before the end.",
  "Informazioni": "About",
  "Trasforma una registrazione audio in un video con sfondo fisso.": "Turns an audio recording into a video with a still background.",
  "Creato da": "Created by",
  "Scarica l'ultima versione": "Download the latest version",
  "Codice sorgente": "Source code",
  "Software libero con licenza GNU AGPL v3, senza alcuna garanzia. Include FFmpeg e x264 (GNU GPL v3).": "Free software under the GNU AGPL v3 license, with no warranty. Includes FFmpeg and x264 (GNU GPL v3).",
  "Chiudi": "Close",
};
// Parole uguali nelle due lingue: servono solo a riconoscere le traduzioni dimenticate.
const SAME = new Set(["Aud2Vid", "Video", "Audio", "Bitrate", "Keyframe", "Italiano", "English", "Base", "−", "+", "MazzMat", "© 2026"]);

function t(text, ...args) {
  if (lang === "en" && !(text in EN) && !SAME.has(text)) console.warn("Traduzione mancante:", text);
  return (lang === "en" && EN[text] || text).replace(/\{(\d)\}/g, (_, n) => args[n]);
}

// Testi scritti nell'HTML. Quelli poi sostituiti dal programma escono da soli
// dalla pagina, quindi ritradurli non ha effetto.
const staticTexts = [];
function collectTexts() {
  const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let n; n = w.nextNode();) {
    const it = n.data.trim();
    if (it && n.parentElement.tagName !== "SCRIPT") staticTexts.push([it, n.data, v => n.data = v]);
  }
  for (const a of ["placeholder", "aria-label"])
    for (const el of document.querySelectorAll(`[${a}]`)) { const it = el.getAttribute(a); staticTexts.push([it, it, v => el.setAttribute(a, v)]); }
}
function applyLanguage(state) {
  lang = state.language; toolError = state.toolError;
  document.documentElement.lang = lang;
  for (const [it, full, set] of staticTexts) set(full.replace(it, () => t(it)));
}

// ---------- Sfondo: la stessa funzione disegna l'anteprima e il PNG finale ----------
const FONT = 'system-ui, -apple-system, "Segoe UI", Roboto, "Noto Sans", sans-serif';

function wrap(ctx, text, max) {
  const lines = [];
  let line = "";
  for (const word of text.trim().split(/\s+/)) {
    const next = line ? line + " " + word : word;
    if (line && ctx.measureText(next).width > max) { lines.push(line); line = word; } else line = next;
  }
  if (line) lines.push(line);
  return lines;
}

function fitText(ctx, text, weight, size, maxWidth, maxLines) {
  if (!text.trim()) return null;
  for (;; size *= 0.93) {
    ctx.font = `${weight} ${size}px ${FONT}`;
    const lines = wrap(ctx, text, maxWidth);
    if (size < 8 || lines.length <= maxLines && lines.every(l => ctx.measureText(l).width <= maxWidth)) {
      // Restringe finché le righe restano le stesse, per non lasciare una parola sola a capo.
      let best = lines;
      for (let w = maxWidth * .97; w > maxWidth * .3; w -= maxWidth * .03) {
        const next = wrap(ctx, text, w);
        if (next.length > lines.length || next.some(l => ctx.measureText(l).width > w)) break;
        best = next;
      }
      return { lines: best, font: ctx.font, lh: size * 1.2 };
    }
  }
}

function draw(canvas) {
  const b = S.background, W = canvas.width = S.video.width, H = canvas.height = S.video.height;
  const ctx = canvas.getContext("2d");
  ctx.fillStyle = b.color;
  ctx.fillRect(0, 0, W, H);
  if (b.useImage && images.image) {
    const i = images.image, k = Math.max(W / i.width, H / i.height);
    ctx.drawImage(i, (W - i.width * k) / 2, (H - i.height * k) / 2, i.width * k, i.height * k);
  }
  if (!b.useText) return;
  if (b.useImage && images.image && (b.title.trim() || b.subtitle.trim())) {
    ctx.fillStyle = "rgba(0,0,0,.45)";
    ctx.fillRect(0, 0, W, H);
  }
  const parts = [];
  if (images.logo) {
    const l = images.logo, k = Math.min(W * .4 / l.width, H * .3 / l.height);
    parts.push({ h: l.height * k, draw: y => ctx.drawImage(l, (W - l.width * k) / 2, y, l.width * k, l.height * k) });
  }
  const text = t => t && parts.push({ h: t.lines.length * t.lh, draw: y => {
    ctx.font = t.font; ctx.fillStyle = b.textColor; ctx.textAlign = "center"; ctx.textBaseline = "middle";
    t.lines.forEach((l, n) => ctx.fillText(l, W / 2, y + (n + .5) * t.lh));
  } });
  text(fitText(ctx, b.title, 700, H * .1, W * .86, 3));
  text(fitText(ctx, b.subtitle, 400, H * .052, W * .86, 2));
  const gap = H * .045;
  let y = (H - parts.reduce((s, p) => s + p.h, gap * (parts.length - 1))) / 2;
  for (const p of parts) { p.draw(y); y += p.h + gap; }
}

function loadImage(name) {
  return new Promise((ok, ko) => {
    if (!name) return ok(null);
    const i = new Image();
    i.onload = () => {
      // Un SVG senza dimensioni esplicite può risultare largo zero.
      if (!i.width || !i.height) { i.width = 600; i.height = 600; }
      ok(i);
    };
    i.onerror = () => ko(new Error(t("Non riesco ad aprire questa immagine.")));
    i.src = "/immagini/" + encodeURIComponent(name);
  });
}

async function setImage(kind, name) {
  images[kind] = await loadImage(name); // se fallisce resta quella di prima
  S.background[kind] = name;
  changed();
}

// ---------- Interfaccia ----------
const errorText = e => String(e && e.message || e);
// message può essere una funzione, così si ritraduce se cambia la lingua.
let message = "";
function status(text, error) { message = text; showStatus(); $("status").classList.toggle("error", !!error); }
function showStatus() { $("status").textContent = typeof message === "function" ? message() : message; }
async function guard(fn) { try { await fn(); } catch (e) { const t = errorText(e); status(t[0].toUpperCase() + t.slice(1), true); } }

const khz = hz => (hz / 1000).toLocaleString(lang) + " kHz";
function clock(sec) {
  sec = Math.round(sec);
  const p = n => String(n).padStart(2, "0");
  return `${Math.floor(sec / 3600)}:${p(Math.floor(sec / 60) % 60)}:${p(sec % 60)}`;
}

let saveTimer;
function changed() {
  render();
  clearTimeout(saveTimer);
  saveTimer = setTimeout(() => api.SaveSettings(S).catch(e => status(() => t("Impostazioni non salvate: {0}", errorText(e)), true)), 300);
}

function render() {
  const b = S.background, v = S.video, a = S.audio;
  $("useImage").checked = b.useImage; $("useText").checked = b.useText;
  $("imageFields").hidden = !b.useImage; $("textFields").hidden = $("logoFields").hidden = $("textColorField").hidden = !b.useText;
  $("dropImage").hidden = !b.image; $("dropLogo").hidden = !b.logo;
  $("pickImage").textContent = t(b.image ? "Cambia immagine" : "Scegli immagine");
  $("pickLogo").textContent = t(b.logo ? "Cambia logo" : "Scegli logo");
  $("colorField").hidden = b.useImage && !!b.image;
  for (const k of ["title", "subtitle", "color", "textColor"]) if ($(k).value !== b[k]) $(k).value = b[k];
  $("videoSummary").textContent = `${v.width}x${v.height} · H.264 ${PROFILES[v.profile]} · ${v.bitrateK} kbps CBR${v.strictCBR ? t(" rigoroso") : ""} · ${v.fps} fps · ${t("keyframe ogni {0} s", v.keyframeSec)}`;
  $("audioSummary").textContent = `AAC · ${khz(a.sampleRate)} · ${a.bitrateK} kbps · ${a.channels === 1 ? "mono" : "stereo"}`;
  const min = (b.useImage && b.image ? 300 : 100) * (v.width * v.height > 1280 * 720 ? 2 : 1);
  $("videoHint").hidden = v.bitrateK >= min;
  $("videoHint").textContent = t("Con questo sfondo e questa risoluzione l'immagine può risultare sgranata: prova almeno {0} kbps.", min);
  renderAudio();
  for (const el of document.querySelectorAll("main button, main input, main select, header button:not(#about)")) el.disabled = busy;
  $("pickOutput").disabled = busy || !tracks.length;
  $("create").hidden = busy; $("cancel").hidden = $("bar").hidden = !busy;
  $("create").disabled = !!blocker();
  $("reveal").hidden = busy || !lastVideo;
  renderEditor();
  draw($("preview"));
}

function blocker() {
  const b = S.background;
  if (toolError) return toolError;
  if (!tracks.length) return t("Scegli la registrazione da convertire.");
  if (!b.useImage && !b.useText) return t("Attiva un'immagine o una scritta per lo sfondo.");
  if (b.useImage && !b.image) return t("Scegli l'immagine di sfondo.");
  if (b.useText && !b.useImage && !b.title.trim() && !b.subtitle.trim() && !b.logo) return t("Scrivi un titolo o scegli un logo.");
  return "";
}
function idle() { status(blocker); }

async function updateOutput() {
  if (!tracks.length || outputConfirmed) return;
  output = await api.SuggestOutput(tracks[0].path, S.outputDir);
}

function ask(title, text, ok) {
  $("askTitle").textContent = title; $("askText").textContent = text; $("askOk").textContent = ok;
  const d = $("askDialog");
  d.returnValue = "";
  d.showModal();
  return new Promise(r => d.addEventListener("close", () => r(d.returnValue === "ok"), { once: true }));
}

async function create() {
  if (busy || blocker()) return;
  stopPlay();
  const source = tracks.map(k => k.path).join("|");
  const b = S.background, title = b.title.trim();
  if (b.useText && title && title === S.lastTitle && source !== S.lastAudio &&
      !await ask(t("Il titolo è quello del video precedente"), t("“{0}” è già stato usato per un'altra registrazione. Va bene anche per questa?", title), t("Crea comunque"))) { $("title").select(); return; }
  if (!outputConfirmed && await api.Exists(output)) {
    if (output === lastVideo) await updateOutput();
    else if (!await ask(t("Il file esiste già"), output, t("Sostituisci"))) return;
    else outputConfirmed = true;
  }
  busy = true; startedAt = Date.now(); lastVideo = "";
  $("bar").removeAttribute("value");
  render(); status(() => t("Preparo la conversione…"));
  const out = output;
  try {
    const c = document.createElement("canvas");
    draw(c);
    const ok = await api.CreateVideo(c.toDataURL("image/png").split(",")[1], tracks.map(k => ({ path: k.path, start: k.start, end: k.end ?? 0 })), out, outputConfirmed, S);
    if (ok) {
      lastVideo = out; outputConfirmed = false;
      S.lastTitle = title; S.lastAudio = source;
      status(() => t("Video creato: {0}", out));
    } else status(() => t("Conversione annullata. Nessun file è stato creato."));
  } catch (e) { const t = errorText(e); status(t[0].toUpperCase() + t.slice(1), true); }
  busy = false;
  changed();
}

// ---------- Finestre dei parametri ----------
const PROFILES = { high: "High", main: "Main", baseline: "Baseline" };
const opts = (list, label) => list.map(x => [String(x), label(x)]);
const choices = () => ({
  video: {
    size: [["854x480", "854x480 (SD)"], ["1280x720", "1280x720 (HD)"], ["1920x1080", "1920x1080 (Full HD)"]],
    fps: opts([10, 25, 30, 50], x => x + " fps"),
    bitrateK: opts([100, 200, 300, 600, 1000, 1500, 3000], x => x + " kbps"),
    keyframeSec: opts([1, 2, 4, 5, 10], x => x === 1 ? t("Ogni secondo") : t("Ogni {0} secondi", x)),
    profile: Object.entries(PROFILES),
  },
  audio: {
    bitrateK: opts([64, 96, 128, 160, 192, 256, 320], x => x + " kbps"),
    sampleRate: opts([44100, 48000], khz),
    channels: [["1", "Mono"], ["2", "Stereo"]],
  },
});

function setupDialog(kind) {
  const d = $(kind + "Dialog"), f = d.querySelector("form");
  const fill = values => {
    for (const [name, list] of Object.entries(choices()[kind])) {
      const cur = name === "size" ? `${values.width}x${values.height}` : String(values[name]);
      const all = list.some(o => o[0] === cur) ? list : [[cur, cur], ...list];
      f.elements[name].replaceChildren(...all.map(([v, t]) => new Option(t, v, false, v === cur)));
    }
    if (kind === "video") f.elements.strictCBR.checked = values.strictCBR;
  };
  $(kind === "video" ? "editVideo" : "editAudio").onclick = () => { fill(S[kind]); d.returnValue = ""; d.showModal(); };
  f.querySelector(".reset").onclick = () => fill(DEFAULTS[kind]);
  d.addEventListener("close", () => {
    if (d.returnValue !== "ok") return;
    const val = n => f.elements[n].value;
    if (kind === "video") {
      const [width, height] = val("size").split("x").map(Number);
      S.video = { width, height, fps: +val("fps"), bitrateK: +val("bitrateK"), keyframeSec: +val("keyframeSec"), profile: val("profile"), strictCBR: f.elements.strictCBR.checked };
    } else S.audio = { bitrateK: +val("bitrateK"), sampleRate: +val("sampleRate"), channels: +val("channels") };
    changed();
  });
  // Invio deve applicare, non premere il primo pulsante (Annulla).
  f.addEventListener("keydown", e => { if (e.key === "Enter" && e.target.tagName !== "BUTTON") { e.preventDefault(); d.close("ok"); } });
}

const SITE = "https://github.com/MazzMat/Aud2Vid";
function setupAbout(version) {
  $("version").textContent = version;
  const open = () => { if (!document.querySelector("dialog[open]")) $("aboutDialog").showModal(); };
  $("about").onclick = open;
  window.runtime.EventsOn("about", open); // dal menu del Mac
  $("openDownload").onclick = () => window.runtime.BrowserOpenURL(SITE + "/releases/latest");
  $("openSource").onclick = () => window.runtime.BrowserOpenURL(SITE);
}

async function start() {
  collectTexts();
  const init = await api.Init(navigator.language);
  S = init.settings; DEFAULTS = init.defaults;
  applyLanguage(init);
  $("language").value = S.language;
  $("language").onchange = e => guard(async () => {
    S.language = e.target.value;
    applyLanguage(await api.SetLanguage(S.language, navigator.language));
    renderTracks(); changed(); showStatus();
  });
  for (const kind of ["image", "logo"])
    try { images[kind] = await loadImage(S.background[kind]); } catch { S.background[kind] = ""; }
  setupDialog("video"); setupDialog("audio"); setupAdvanced(); setupAbout(init.version);

  for (const k of ["useImage", "useText"]) $(k).onchange = e => { S.background[k] = e.target.checked; changed(); idle(); };
  for (const k of ["title", "subtitle", "color", "textColor"]) $(k).oninput = e => { S.background[k] = e.target.value; changed(); idle(); };
  const pick = kind => guard(async () => { const n = await api.ChooseImage(); if (n) { await setImage(kind, n); idle(); } });
  $("pickImage").onclick = () => pick("image");
  $("pickLogo").onclick = () => pick("logo");
  $("dropImage").onclick = () => guard(async () => { await setImage("image", ""); idle(); });
  $("dropLogo").onclick = () => guard(async () => { await setImage("logo", ""); idle(); });
  $("pickAudio").onclick = () => guard(async () => { const p = await api.ChooseAudio(false); if (p && p.length) await replaceAudio(p[0]); });
  $("pickOutput").onclick = () => guard(async () => {
    const p = await api.ChooseOutput(output);
    if (!p) return;
    output = p; outputConfirmed = true;
    S.outputDir = p.replace(/[\\/][^\\/]*$/, "") || "/";
    changed();
  });
  $("create").onclick = () => guard(create);
  $("cancel").onclick = () => { status(() => t("Annullo…")); api.Cancel(); };
  $("reveal").onclick = () => guard(() => api.Reveal(lastVideo));

  window.runtime.EventsOn("progress", p => {
    if (!busy || !p.total) return;
    const k = Math.min(1, p.seconds / p.total), left = (Date.now() - startedAt) / 1000 * (1 - k) / k;
    $("bar").value = k;
    status(`${Math.floor(k * 100)}%` + (k > .02 && isFinite(left) ? (left < 60 ? t(" · mancano circa {0} secondi", Math.ceil(left)) : t(" · mancano circa {0} minuti", Math.ceil(left / 60))) : ""));
  });
  window.runtime.OnFileDrop((x, y, paths) => guard(async () => {
    if (busy || !paths.length || document.querySelector("dialog[open]")) return;
    if (!/\.(png|jpe?g|webp|svg|gif|bmp)$/i.test(paths[0])) {
      if (!S.advanced && paths.length === 1) return replaceAudio(paths[0]);
      if (!S.advanced) setMode(true); // più file insieme si gestiscono in Avanzata
      return addAudio(paths);
    }
    const name = await api.ImportImage(paths[0]);
    await setImage("image", name);
    S.background.useImage = true;
    changed(); idle();
  }), false);
  renderTracks(); render(); idle();
  fitWindow();
}
window.addEventListener("load", () => start().catch(e => status(errorText(e), true)));
