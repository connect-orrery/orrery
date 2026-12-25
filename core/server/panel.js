"use strict";

// The panel is drawn from what the service last said, and drawn again when
// that or the owner's place in it changes.

const onHost = !!window.orreryStart;
// match returns the language for a locale, as words.Match does.
const match = l => /^zh-(hant|tw|hk|mo)\b/i.test(l) ? "zh-tw" : l.toLowerCase().split("-")[0];
// The system's languages come in order of preference. English needs no words.
const lang = setup.settings.language !== "auto" ? setup.settings.language
  : (navigator.languages || []).map(match).find(l => l === "en" || setup.words[l]) || "en";
const words = setup.words[lang] || {};
// Dates and times follow the region too, where the system gives one.
const locale = (navigator.languages || []).find(l => match(l) === lang) || lang;

// gap goes between two sentences. Chinese and Japanese have none there.
const gap = /^(zh|ja)/.test(lang) ? "" : " ";
document.documentElement.lang = lang;
document.documentElement.dataset.theme = setup.settings.theme !== "auto" ? setup.settings.theme
  : matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";

const t = text => words[text] || text;
// say marks a text that is translated where it is shown.
const say = text => text;
const fill = (text, values) => t(text).replace(/\{(\w+)\}/g, (all, k) => k in values ? values[k] : all);

// An Asian keyboard can type wide digits and dots.
const plain = s => s.normalize("NFKC").replace(/。/g, ".").trim();
const cap = s => s.charAt(0).toUpperCase() + s.slice(1);

// sentence shows what the service says went wrong as a sentence. Not every
// cause has a translation, so one that has none is named as a detail.
function sentence(text) {
  const known = lang === "en" || words[text], stop = known && /^(ja|zh)/.test(lang) ? "。" : ".";
  const s = cap(t(text)) + (/[.!?。！？]$/.test(t(text)) ? "" : stop);
  return known ? s : t("Something went wrong. The details, in English:") + " " + s;
}

/* Talking to the service */

const pending = new Map();
// An answer meant for the page before a reload must not fit a new call.
let nextCall = Date.now();

window.orreryDone = (id, ok, value) => {
  const p = pending.get(id);
  if (!p) return;
  pending.delete(id);
  if (ok) p.resolve(value); else p.reject(new Error(value));
};

async function fetchCall(method, path, body) {
  const res = await fetch(path, {
    method,
    body: body || undefined,
    headers: body ? { "Content-Type": "application/json" } : {},
    cache: "no-store",
    // A PC that is off does not refuse, it just never answers.
    signal: path === "/v1/status" ? AbortSignal.timeout(10000) : undefined,
  }).catch(e => { throw e.name === "TimeoutError" ? e : new Error(say("Can't reach this PC")); });
  const text = await res.text();
  return { status: res.status, body: text ? JSON.parse(text) : null };
}

// call goes through the desktop app's bridge when there is one.
function call(method, path, body) {
  if (!onHost) return fetchCall(method, path, body);
  return new Promise((resolve, reject) => {
    const id = ++nextCall;
    pending.set(id, { resolve, reject });
    window.orreryStart(id, method, path, body).catch(e => { pending.delete(id); reject(e); });
  });
}

async function api(method, path, body) {
  const res = await call(method, path, body ? JSON.stringify(body) : "");
  if (res.status >= 400) throw new Error((res.body && res.body.error) || "HTTP " + res.status);
  return res.body;
}

const get = path => api("GET", path);
const post = (path, body) => api("POST", path, body || {});
const pause = ms => new Promise(r => setTimeout(r, ms));

/* Building the page */

function el(tag, cls, ...children) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  e.append(...children.filter(c => c !== null && c !== undefined));
  return e;
}

// press makes a plain button. Its id lets it keep the focus when the page is
// drawn again.
function press(cls, id, onClick, ...children) {
  const b = el("button", cls, ...children);
  b.type = "button";
  b.dataset.id = id;
  b.addEventListener("click", onClick);
  return b;
}

const button = (text, cls, id, onClick) => press("btn " + cls, id, onClick, t(text));

// unless makes a button wait while busy is true.
const unless = (busy, b) => Object.assign(b, { disabled: !!busy });

// formOf makes a form that does act when it is sent.
function formOf(cls, act, ...children) {
  const f = el("form", cls, ...children);
  f.addEventListener("submit", ev => { ev.preventDefault(); act(); });
  return f;
}

const shapes = {
  tv: ["M5 5h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2z", "M8 21h8"],
  phone: ["M9 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z", "M11 18h2"],
  house: ["M4 11l8-7 8 7v8a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1z", "M10 20v-6h4v6"],
  pin: ["M12 21c4-4.5 6.5-7.7 6.5-11a6.5 6.5 0 1 0-13 0c0 3.3 2.5 6.5 6.5 11z", "M12 8a2 2 0 1 0 0 4a2 2 0 1 0 0-4z"],
  globe: ["M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18z", "M3 12h18", "M12 3c5 5 5 13 0 18c-5-5-5-13 0-18z"],
  pc: ["M7 5h10a2 2 0 0 1 2 2v8H5V7a2 2 0 0 1 2-2z", "M3 19h18"],
};

function drawing(size, cls, paths, attributes) {
  const ns = "http://www.w3.org/2000/svg";
  const s = document.createElementNS(ns, "svg");
  s.setAttribute("viewBox", "0 0 " + size + " " + size);
  if (cls) s.setAttribute("class", cls);
  for (const d of paths) {
    const p = document.createElementNS(ns, "path");
    p.setAttribute("d", d);
    for (const [k, v] of Object.entries(attributes)) p.setAttribute(k, v);
    s.append(p);
  }
  return s;
}

const picture = type => el("span", "pic", drawing(24, "", shapes[type] || shapes.tv,
  { fill: "none", stroke: "currentColor", "stroke-width": 1.8, "stroke-linecap": "round", "stroke-linejoin": "round" }));

// pictured is a button with a picture, a name and a line about it.
const pictured = (cls, id, onClick, shape, name, sub, ...more) => press("card " + cls, id, onClick, picture(shape),
  el("span", "", el("span", "name", name), el("br"), el("span", "sub", ...sub)), ...more);

function link(key) {
  const a = el("a", "", links[key] || "");
  a.href = links[key] || "#";
  a.target = "_blank";
  a.rel = "noopener noreferrer";
  a.addEventListener("click", ev => {
    if (!window.orreryOpen) return;
    ev.preventDefault();
    window.orreryOpen(key);
  });
  return a;
}

// qrCode shows a link for a phone to scan, unless a phone is showing it.
function qrCode(key) {
  const rows = codes[key];
  if (!rows || (!onHost && matchMedia("(max-width: 640px)").matches)) return null;
  return drawCode(rows, "qr", t("QR code: ") + links[key]);
}

function drawCode(rows, cls, label) {
  let d = "";
  rows.forEach((row, y) => [...row].forEach((m, x) => { if (m === "1") d += "M" + (x + 4) + " " + (y + 4) + "h1v1h-1z"; }));
  const s = drawing(rows.length + 8, cls, [d], { fill: "#000000" });
  s.setAttribute("role", "img");
  s.setAttribute("aria-label", label);
  s.setAttribute("shape-rendering", "crispEdges");
  return s;
}

const scan = (key, type) => el("div", "scan", type === "phone" ? qrCode(key) : null, link(key));

function steps(items) {
  return el("ol", "steps", ...items.map(([text, extra, done], i) => el("li", "",
    el("span", "num" + (done ? " live" : ""), done ? "✓" : String(i + 1)),
    el("div", "stack", el("p", "", text), ...(extra || [])))));
}

// copyBox shows text with a button that copies it.
function copyBox(text, cls = "", label = "Copy") {
  const pre = el("pre", "exact " + cls, text);
  const b = button(label, "", "copy " + text.length, async () => {
    if (!onHost && navigator.clipboard && await navigator.clipboard.writeText(text).then(() => true, () => false)) {
      b.textContent = t("Copied");
      return;
    }
    // The desktop app's page has no clipboard access, but it can copy a
    // selection.
    const selection = getSelection(), range = document.createRange();
    range.selectNodeContents(pre);
    selection.removeAllRanges();
    selection.addRange(range);
    const ok = document.execCommand("copy");
    if (ok) selection.removeAllRanges();
    b.textContent = t(ok ? "Copied" : onHost ? say("Press Ctrl+C to copy") : say("Hold the text to copy it"));
  });
  return el("div", "stack", pre, b);
}

const row = (title, sub, ...controls) => el("div", "row",
  el("div", "", el("div", "name", title), sub ? el("div", "sub", sub) : null), ...controls);

// wide is a row whose controls go below the text on a phone.
const wide = r => { r.classList.add("two"); return r; };

// problem is the text of a row that says what went wrong.
const problem = text => el("span", "fail", sentence(text));

// switchRow is a row with a switch, or only with the text if there is no onChange.
function switchRow(id, label, text, on, onChange, busy) {
  const b = onChange && unless(busy, press("switch", id, () => onChange(!on)));
  if (b) for (const [k, v] of [["role", "switch"], ["aria-checked", on], ["aria-label", t(label)]]) b.setAttribute(k, v);
  return row(t(label), text, b);
}

// options shows the named entries of table, which have a title and a text, to
// choose one from.
function options(label, table, names, chosen, onChoose) {
  const box = el("div", "options", ...names.map(role => {
    const o = press("option", "option " + role, () => onChoose(role, o), el("span", "name", t(table[role][0])), el("span", "sub", t(table[role][1])));
    o.setAttribute("role", "radio");
    o.setAttribute("aria-checked", String(role === chosen));
    return o;
  }));
  // The arrow keys move between them, but only the owner chooses.
  box.addEventListener("keydown", ev => {
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[ev.key], all = [...box.children];
    if (!step) return;
    ev.preventDefault();
    all[(all.indexOf(document.activeElement) + step + all.length) % all.length].focus();
  });
  box.setAttribute("role", "radiogroup");
  box.setAttribute("aria-label", t(label));
  return box;
}

/* The dialog */

let sheet = null;

// openSheet shows what build returns. It is built again whenever the page is,
// so that steps in it follow along.
function openSheet(title, build) {
  sheet = { title, build };
  document.getElementById("sheet-close").hidden = false;
  drawSheet();
  const dialog = document.getElementById("sheet");
  if (!dialog.open) dialog.showModal();
  document.getElementById("sheet-body").scrollTop = 0;
}

const closeSheet = () => document.getElementById("sheet").close();

function drawSheet() {
  if (!sheet) return;
  const body = document.getElementById("sheet-body"), active = document.activeElement;
  document.getElementById("sheet-title").textContent = sheet.title;
  // Do not take away what the owner is typing into.
  if (active.tagName === "INPUT" && body.contains(active)) return;
  keepFocus(() => body.replaceChildren(...sheet.build().filter(Boolean)));
}

document.getElementById("sheet").addEventListener("close", () => { sheet = null; line = {}; });
document.getElementById("sheet").addEventListener("click", ev => { if (ev.target.id === "sheet") closeSheet(); });
document.getElementById("sheet-close").textContent = t("Close");
document.getElementById("sheet-close").addEventListener("click", closeSheet);

// ask shows a question and runs act if the owner agrees.
function ask(title, text, agree, act) {
  openSheet(title, () => [el("p", "", text), el("div", "foot",
    button("Cancel", "quiet", "ask no", closeSheet),
    button(agree, "", "ask yes", () => { closeSheet(); act(); }))]);
  // Cancel already closes a question.
  document.getElementById("sheet-close").hidden = true;
}

const tell = (title, ...lines) => openSheet(title, () => lines.map(line => el("p", "", line)));

// tried waits for something the owner asked for, tells them if it did not work, and
// returns whether it did.
const tried = work => work.then(() => true, e => { tell(t("That did not work"), sentence(e.message)); return false; });

/* What the service said */

let status = null, devices = null, deviceError = "", addons = { addons: [], waiting: [] }, offline = false;
let links = {}, codes = {}, hostAddress = "";
// missed counts the tries in a row that did not reach the service.
let missed = 0;
// steady is whether one miss means that the PC is out of reach.
let steady = false;
// work holds the last run of each connection check and add-on command.
const work = new Map();

// shut reports whether somebody at the PC locked it, which closes this page on
// phones.
const shut = () => !onHost && !!status && !!status.lockedAtPC;

// A phone that comes with AmneziaWG sees nothing before it was confirmed at the PC,
// and locking the PC disconnects it, too.
const unconfirmed = () => !!status && !!status.confirm;
let lockedHere = false;

// alone is whether this page has nothing to show but one message.
const alone = () => shut() || unconfirmed() || lockedHere;

async function load() {
  const before = JSON.stringify([status, devices, deviceError, addons, offline, lockedHere]);
  try {
    status = await get("/v1/status");
    lockedHere = false;
    // A page that failed to load for lack of a connection tries again.
    if (offline) settingsError = "";
    offline = false;
    missed = 0;
    steady = true;
  } catch (e) {
    // Orrery may have just started, and its service with it. A phone that was
    // just unlocked needs a moment for its connection, too.
    offline = offline || steady || ++missed > 5 || e.name === "TimeoutError";
    if (!offline) setTimeout(load, 1000);
  }
  if (status && !offline && !alone()) {
    try {
      devices = (await get("/v1/devices")).devices;
      deviceError = "";
    } catch (e) {
      deviceError = e.message;
    }
    addons = await get("/v1/addons").catch(() => addons);
    if (!hostAddress || (status.remote || {}).url !== links.panel) {
      const g = await get("/v1/guide").catch(() => null);
      if (g) ({ links, qr: codes, address: hostAddress } = g);
    }
  }
  if (before !== JSON.stringify([status, devices, deviceError, addons, offline, lockedHere])) draw();
  offerNews();
  offerHelp();
  if (status && !offline && !alone() && !looked) loadStatusPage();
}

// follow waits for a run to end, showing it under key as it goes.
async function follow(key, start) {
  if ((work.get(key) || {}).state === "running") return;
  const show = run => { work.set(key, run); draw(); };
  show({ state: "running" });
  try {
    let run = await start();
    while (run.state === "running") {
      show(run);
      run = await get("/v1/addons/runs/" + encodeURIComponent(run.id) + "?wait=1");
    }
    show(run);
  } catch (e) {
    show({ state: "failed", error: e.message });
  }
}

/* Places in the panel */

// place is where the owner is: a page, and what it is about.
let place = { page: setup.page || "home", step: 1 };

function go(next, replace) {
  place = next;
  if (next.page === "status") fresh = false;
  if (next.page === "software") software = null;
  // The desktop app's page has no address, so only a browser keeps history.
  if (!onHost) history[replace ? "replaceState" : "pushState"](next, "");
  arrive();
  scrollTo(0, 0);
}

addEventListener("popstate", ev => { place = ev.state || { page: "home" }; arrive(); });

// arrive draws the page the owner went to. If what they pressed is gone, its
// heading gets the focus, so that a screen reader says where they are.
function arrive(within = "#main") {
  settingsError = "";
  draw();
  const heading = document.querySelector(within + " h1");
  if (!heading || document.activeElement !== document.body) return;
  heading.tabIndex = -1;
  heading.focus();
}

// keepFocus draws a part of the page again and leaves the owner where they were:
// what they had opened or closed stays so, and what had the focus gets it back.
function keepFocus(change) {
  const id = document.activeElement.dataset.id;
  const name = s => s.dataset.id || s.textContent;
  const open = new Map([...document.querySelectorAll("summary")].map(s => [name(s), s.parentElement.open]));
  change();
  for (const s of document.querySelectorAll("summary")) if (open.has(name(s))) s.parentElement.open = open.get(name(s));
  if (!id || document.activeElement !== document.body) return;
  const again = [...document.querySelectorAll("[data-id]")].find(e => e.dataset.id === id);
  if (again) again.focus();
}

function draw() {
  if (alone()) {
    place = { page: "home" };
    if (sheet) closeSheet();
    sheet = null;
  }
  document.getElementById("nav").hidden = alone();
  const pages = { home, device, add, status: statusPage, settings, software: softwarePage, control: controlPage };
  const main = document.getElementById("main"), key = JSON.stringify(place);
  // Keep a form the owner is filling in, and what their fingers are on.
  const filling = place.page === "add" && place.step === pinPage || place.page === "control";
  if (!filling || main.dataset.place !== key) {
    main.dataset.place = key;
    document.body.dataset.page = place.page;
    keepFocus(() => main.replaceChildren(...pages[place.page]().filter(Boolean)));
  }
  const current = { status: "status", settings: "settings", software: "settings" }[place.page] || "home";
  keepFocus(() => document.getElementById("nav").replaceChildren(
    ...[["home", say("Devices")], ["status", say("Status")], ["settings", say("Settings")]].map(([page, text]) => {
      const b = press("", "nav " + page, () => go({ page }), t(text));
      if (page === current) b.setAttribute("aria-current", "page");
      if (page === "status" && (checks || []).some(c => c.level !== "ok")) {
        b.append(el("i", "dot"));
        b.setAttribute("aria-label", t(text) + ": " + t("Something needs attention"));
      }
      return b;
    })));
  drawSheet();
  keepControl();
  fitControl();
}

const hero = (title, text, ...actions) => el("div", "hero",
  el("div", "", el("h1", "", title), text ? el("p", "sub", text) : null),
  actions.some(Boolean) ? el("div", "actions", ...actions) : null);

/* Devices */

const roles = {
  monitor: [say("View only"), say("An extra screen that can't control the PC.")],
  tv: [say("View and use a gamepad"), say("For a TV. No keyboard or mouse.")],
  mobile: [say("View and tap"), say("For a phone or tablet. Touch and mouse, but no typing.")],
  pc: [say("Full control"), say("Full keyboard and mouse. Only for a device you trust.")],
};

const hostName = () => status && status.engine ? status.engine.hostName : t("This PC");

function home() {
  if (lockedHere) return [hero(t("Locked"), t("This phone is disconnected, too. Only at the PC can you unlock it."))];
  if (offline) {
    return [onHost ? hero(t("Orrery is not running"), t("Open it again from the Start menu."))
      : updating ? hero(t("Orrery is updating"), t("It closes and opens again. Stay here: this page comes back by itself, usually within a minute."))
      : hero(t("Can't reach this PC"), t(overLine() ? "Check that AmneziaWG is on, that the PC is on and not asleep, and that Orrery runs on it. If the PC was locked, only the PC can unlock it."
        : "Check that the PC is on and not asleep, that Orrery runs on it, and that Tailscale is connected on this device.")),
      onHost || updating || overLine() ? null : el("div", "card notice", row(t("Has the PC just restarted?"), t("Start the stream in Moonlight and sign in to Windows. Orrery then opens by itself.")))];
  }
  if (!status) return [hero(t("Connecting…"), "")];
  if (unconfirmed()) return [hero(t("Confirm this phone at the PC"), t("Orrery on the PC shows a number, too. If it is this one, let the phone in there.")), el("p", "exact big", status.confirm)];
  if (shut()) return [hero(t("Locked at the PC"), t("No device can connect until somebody at the PC unlocks it."))];
  const out = [];
  if (status.locked) {
    out.push(hero(t("Locked"), t("No device can connect to this PC until you unlock it."), button("Unlock", "", "lock", () => setLock(false))));
  } else if (!status.engine) {
    out.push(hero(t("Streaming is not working"), engineText(),
      startButton(), button("See what's wrong", "quiet", "problems", () => go({ page: "status" }))));
  } else {
    const lock = press("btn danger", "lock", askLock, el("span", "long", t("Disconnect all and lock")), el("span", "short", t("Lock")));
    out.push(hero(t("Ready to connect"), fill("{host} is ready. Open Moonlight on a device to use it.", { host: hostName() }), devices && devices.length ? lock : null));
  }
  if (status.update && status.update.version) out.push(el("div", "card notice", updateRow()));
  if (status.paused) out.push(pausedCard(status.paused));
  if (onHost) out.push(...(devices || []).filter(d => d.line && d.line.number).map(d => el("div", "card notice", row(fill("{name} wants to open Orrery", { name: d.name }),
    t("Compare the number on the phone before you let it in."), button("Compare", "", "line compare", () => openPhonePage(d))))));
  out.push(...(devices || []).filter(d => d.line && d.line.changed).map(d => el("div", "card notice", row(fill("{name} needs a new code", { name: d.name }),
    t("Your home has a new internet address. AmneziaWG on the phone still looks for the old one."), awayButton("", d.type, d)))));
  if (status.engine && !status.locked) out.push(...detours().map(helpCard));
  out.push(controlRow());
  out.push(...(addons.waiting || []).map(approvalCard));
  // A stopped engine is explained above.
  if (!devices) return [...out, deviceError && status.engine ? el("div", "card notice", row(sentence(deviceError), "",
    button("See what's wrong", "quiet", "problems", () => go({ page: "status" })))) : null];
  // Without streaming, or when locked, no device can be added.
  const usable = !!status.engine && !status.locked;
  if (!devices.length && usable) {
    const img = el("img");
    img.alt = "";
    img.src = document.getElementById("logo").src;
    return [...out.slice(1), el("div", "empty", img, el("h1", "", t("Use this PC on any screen")),
      el("p", "", t("Start by adding a device. It takes about 3 minutes, and Orrery guides you through it.")),
      button("Add your first device", "", "add", startAdding))];
  }
  out.push(el("div", "grid" + (status.locked ? " off" : ""), ...devices.map(deviceCard),
    !usable ? null : press("card add", "add", startAdding, el("span", "name", t("+ Add a device")), el("span", "sub", t("A TV, phone, tablet or another PC")))));
  return out;
}

// mayRepair says that this page may restart and update the engine: at this PC,
// where Windows asks the owner, or on a phone once this PC has allowed that.
const mayRepair = () => onHost || !!(status.update && status.update.phone);

const restarting = () => status.restart || {};

const engineText = () => restarting().working ? t(onHost ? "Starting. If Windows asks for permission, choose Yes." : "Starting. This can take a minute.")
  : (restarting().error ? sentence(restarting().error) + gap : "") + t("The streaming engine on this PC is not running.");

// startButton starts an engine that has stopped.
const startButton = () => mayRepair() ? restartButton("Start it", "", restartEngine) : null;

const restartButton = (text, cls, act) => unless(restarting().working, button(text, cls, "restart engine", act));

// restartSection starts an engine again that runs but no longer does its work.
function restartSection() {
  if (!mayRepair() || !status.engine && !restarting().working) return [];
  const { working, error } = restarting();
  return [el("h2", "", t("Streaming engine")), el("div", "card", row(t("Restart streaming"), working ? engineText() : error ? problem(error)
    : t("Helps when a device can't connect or shows no picture. It takes less than a minute."),
  restartButton("Restart", "quiet", () => ask(t("Restart streaming?"), t("Devices that are streaming now are disconnected."), say("Restart"), restartEngine))))];
}

const restartEngine = () => engineWork("/v1/engine/restart", restarting);

// engineWork asks for work on the engine and shows it until job says it is done.
async function engineWork(path, job) {
  if (!await tried(post(path))) return;
  do {
    await load();
    draw();
    await pause(1500);
  } while (job().working && !offline);
  await load();
  if (place.page === "status") return loadStatusPage();
  draw();
}

const repairing = () => status.repair || {};

// repairText is about an engine that was installed anew or that no longer takes
// Orrery's login. Only someone at this PC can set it up again.
const repairText = () => repairing().working ? t("Repairing. If Windows asks for permission, choose Yes.")
  : repairing().error ? sentence(repairing().error)
  : t(onHost ? "This can happen after the streaming engine was installed again. Orrery can set it up once more. You may have to add your devices again."
    : "Open Orrery at the PC and choose “Repair” under “Status”.");

const repairButton = () => unless(repairing().working, button("Repair", "", "repair engine",
  () => ask(t("Repair the streaming engine?"), t("Devices that are streaming now are disconnected."), say("Repair"), () => engineWork("/v1/engine/repair", repairing))));

// pausedCard offers to end an app a device left open. Orrery ends the desktop
// by itself, but any other app may have unsaved work.
function pausedCard(app) {
  const end = () => ask(fill("End {app}?", { app }), t("Anything not saved in it may be lost."), say("End it"), async () => {
    await tried(post("/v1/end"));
    await load();
  });
  return el("div", "card notice", row(fill("{app} is still open on this PC", { app }),
    t("No device is connected to it. This PC keeps an extra screen for it, so you can go on from a device. End it and your screens go back to how they were."),
    button("End it", "quiet", "end", end)));
}

const deviceCard = d => pictured("device" + (d.active ? " lit" : ""), "device " + d.id, () => go({ page: "device", id: d.id }), d.type, d.name, deviceState(d),
  el("span", "chip", t("Allowed: ") + (d.role ? t(roles[d.role][0]) : t("Custom permissions"))));

// ended reports whether the time of a guest's device is up.
const ended = d => !!d.until && new Date(d.until) <= new Date();

function deviceState(d) {
  const limit = d.until && !ended(d) ? " · " + fill("until {time}", { time: when(d.until) }) : "";
  if (ended(d)) return [t("Its time is up")];
  if (status.locked) return [t("Locked")];
  if (d.active && status.engine) return [el("span", "live", t("Streaming now")), (quality(d.active) ? " · " + quality(d.active) : "") + limit];
  if (!d.enabled) return [t("Blocked")];
  return [(d.last ? t("Last used: ") + when(d.last.end) : t("Not used yet")) + limit];
}

function quality(s) {
  const size = !s.height ? "" : s.height >= 2160 ? "4K" : s.height + "p";
  return [size && s.fps ? size + " " + fill("{n} fps", { n: s.fps }) : size, s.route && !s.route.near ? t("away from home") : ""].filter(Boolean).join(" · ");
}

function when(iso) {
  const at = new Date(iso), today = new Date(), yesterday = new Date(), tomorrow = new Date();
  yesterday.setDate(today.getDate() - 1);
  tomorrow.setDate(today.getDate() + 1);
  const time = at.toLocaleTimeString(locale, { hour: "numeric", minute: "2-digit" });
  if (at.toDateString() === today.toDateString()) return t("today") + " " + time;
  if (at.toDateString() === yesterday.toDateString()) return t("yesterday") + " " + time;
  if (at.toDateString() === tomorrow.toDateString()) return t("tomorrow") + " " + time;
  const far = Math.abs(at - today) > 180 * 24 * 3600e3;
  return at.toLocaleDateString(locale, { month: "short", day: "numeric", year: far ? "numeric" : undefined }) + " " + time;
}

function lasted(s) {
  const minutes = Math.max(1, Math.round((new Date(s.end) - new Date(s.start)) / 60000));
  if (minutes < 60) return fill("{n} min", { n: minutes });
  const h = Math.floor(minutes / 60), m = minutes % 60;
  return m ? fill("{h} h {m} min", { h, m }) : fill("{h} h", { h });
}

function askLock() {
  const busy = devices.filter(d => d.active).map(d => d.name);
  ask(t("Disconnect all and lock?"), (busy.length ? fill("Streaming stops at once on: {names}.", { names: busy.join(", ") }) + gap : "")
    + t(onHost ? say("No device can connect until you unlock it at this PC. A phone cannot do that.") : overLine() ? say("This phone will be disconnected, too. Only at the PC can you unlock it.")
      : say("No device can connect to this PC until you unlock it.")), say("Disconnect and lock"), () => setLock(true));
}

async function setLock(on) {
  const worked = await tried(post(on ? "/v1/lock" : "/v1/unlock").then(res => { if (res.problems) tell(t("Not everything worked"), ...res.problems); }));
  if (on && worked && overLine()) {
    lockedHere = true;
    return draw();
  }
  await load();
}

function device() {
  const d = (devices || []).find(x => x.id === place.id);
  const back = press("back", "back", () => go({ page: "home" }), "‹ " + t("All devices"));
  if (!d) return [back, hero(t("This device is gone"), t("It was removed from this PC."))];
  const choose = role => {
    if (role === d.role) return;
    const set = () => change(d, "role", { role });
    if (role !== "pc") return set();
    ask(t("Give full control?"), fill("Whoever uses {name} can then do anything on this PC, as if they sat in front of it.", { name: d.name }), say("Give full control"), set);
  };
  const remove = () => ask(fill("Remove {name}?", { name: d.name }),
    (d.active ? t("It is streaming and will stop at once.") + gap : "") + t("To use it again you would have to add it again."), "Remove",
    async () => { if (await change(d, "remove")) go({ page: "home" }, true); });
  return [
    back,
    el("div", "hero", picture(d.type), el("div", "", el("h1", "", d.name), el("p", "sub", ...deviceState(d)),
      d.active && d.active.route && !d.active.route.near ? el("p", "sub", connection(d.active.route)) : null),
      d.active && status.engine ? el("div", "actions", stopButton(d)) : null),
    d.limit ? limitCard(d) : null,
    el("h2", "", t("What it can do")),
    options(say("What it can do"), roles, Object.keys(roles), d.role, choose),
    el("div", "card", untilRow(d)),
    ...screenSection(d),
    el("h2", "", t("Where it works")),
    el("div", "card",
      row(t("At home"), t("On the same network as this PC. Nothing to set up.")),
      row(t("Away from home"), t(d.line ? leaveHome : d.type === "tv" ? say("Only needed when the TV is in another home than this PC.")
        : say("Set it up once, before you leave home.")), awayButton("quiet", d.type, d)),
      lineRow(d)),
    ...addonSection(d),
    el("h2", "", t("More")),
    el("div", "card",
      // One that is connected for add-ons is a TV.
      d.address ? null : choice("type", say("Kind of device"), d.type, Object.keys(types).map(type => [type, types[type][0]]), type => change(d, "type", { type })),
      row(t("Rename"), fill("Now called “{name}”", { name: d.name }), button("Change", "quiet", "rename", () => rename(d))),
      row(t("Remove this device"), t("It can no longer connect to this PC, unless you add it again."), button("Remove", "danger", "remove", remove))),
  ];
}

// limitCard says that a device gets less because its network was too slow or
// lost data.
const limitCard = d => el("div", "card notice", row(t(d.limit.kbps ? "The network is slow, so the quality is lower" : "The network loses data, so the quality is lower"),
  d.limit.kbps ? fill("The picture had stopped moving. This device now gets at most {n} Mbit/s when it connects. The full quality comes back by itself later.", { n: (d.limit.kbps / 1000).toLocaleString(locale, { maximumFractionDigits: 1 }) })
    : t("The picture had stuttered. This device now gets extra data for repairs. The full quality comes back by itself later."),
  button("Full quality now", "quiet", "lift", () => change(d, "lift"))));

// stopButton ends the stream of one device, which may connect again.
function stopButton(d) {
  const b = button("Stop streaming", "quiet", "stop", async () => {
    b.disabled = true;
    await change(d, "disconnect");
    b.disabled = false;
  });
  return b;
}

const screens = {
  extend: [say("One more screen"), say("This device becomes one more screen. The PC’s own screens stay on and keep their windows.")],
  only: [say("Only this screen"), say("All windows open here. The PC’s own screens turn off until you disconnect.")],
  mirror: [say("Same as the PC"), say("You see the PC’s main screen, and so does whoever sits there.")],
};

// leaving is how to end a stream on each type of device.
const leaving = {
  tv: say("Press Back on the remote. On a gamepad, hold Start, Select, L1 and R1 together."),
  phone: say("iPhone and iPad: swipe in from the left edge of the screen. Android: go back."),
  pc: say("Windows and Linux: Ctrl + Alt + Shift + Q. Mac: Control + Option + Shift + Q."),
};

// verdicts are the one-line answers to why a stream is slow.
const verdicts = {
  pc: say("The problem is this PC"),
  network: say("The problem is the network"),
  device: say("This PC and the network are fine"),
};

// touchHelp makes a phone as handy as a laptop's touchpad.
const touchHelp = typing => {
  const r = row(t("Use it like a touchpad"), t("One finger moves the mouse and a tap clicks. Two fingers scroll, and a tap with two is a right click.") + gap
    + t(typing ? say("Tap with three fingers for the keyboard.") : say("To type, give it full control, then tap with three fingers for the keyboard.")));
  r.firstChild.append(el("p", "sub", t("On an iPhone or iPad, open Moonlight's settings, set Touch Mode to Touchpad and On-Screen Controls to Off. Android does this by itself.")));
  return r;
};

// sharpRow helps a device whose picture is small, because Moonlight starts that
// way on phones and TVs. Away from home it may be so on purpose, and a slow
// network could not carry more.
function sharpRow(d) {
  const s = d.active || d.last;
  return !d.limit && s && s.height && s.height <= 720 && (!s.route || s.route.near) ? row(t("Get a sharper picture"),
    fill("Its picture is only {size}. In Moonlight's settings, choose the resolution and the frame rate that its screen has.", { size: s.height + "p" })) : null;
}

// manageRow leads to this page on the phone. A phone that shows it needs no
// such hint. One with a key gets there over AmneziaWG, unless it is only here for
// a limited time.
function manageRow(d) {
  if (!onHost || d && d.line && d.until) return null;
  const keyed = !!(d && d.line), on = keyed && d.line.page;
  return row(t("Manage Orrery from this phone"), t(!on ? "Add devices, even ones in another home, approve requests and lock this PC. It sits on the phone's home screen like an app."
    : d.line.opened ? "On. The phone opens this page while AmneziaWG is on." : "On, but the phone has not opened it yet."),
  button("Show me how", "quiet", "page steps", keyed ? () => openPhonePage(d) : showPageSteps),
  on ? button("Turn off", "danger", "line page off", () => change(d, "page", { on: false })) : null);
}

const partNames = { "stream.pc": say("This PC"), "stream.network": say("Network"), "stream.device": say("Device") };

// connection says how a stream went over the tailnet. Delays are in
// nanoseconds.
const connection = r => t("Connection: ") + t(r.relay ? "over a Tailscale server" : "direct")
  + (r.delay ? " · " + fill("{ms} ms there and back", { ms: Math.round(r.delay / 1e6) }) : "");

// openDiagnosis looks for what slows down a device's stream.
function openDiagnosis(d) {
  let found = null, error = "";
  const now = () => (devices || []).find(x => x.id === d.id) || d;
  const look = async () => {
    found = null;
    error = "";
    drawSheet();
    try {
      found = await get("/v1/devices/" + encodeURIComponent(d.id) + "/diagnosis");
    } catch (e) {
      error = e.message;
    }
    drawSheet();
  };
  const again = () => el("div", "", button("Check again", "quiet", "diagnose again", look));
  openSheet(fill("{name}: slow or choppy?", { name: d.name }), () => {
    if (error) return [el("p", "fail", sentence(error)), again()];
    if (!found) return [el("p", "", t("Checking…"))];
    if (!found.part) {
      return [el("p", "", t("Not enough to go by yet.")), el("p", "sub", t("Stream for half a minute, and move something on the screen meanwhile. Then check again, also while it streams.")), again()];
    }
    const s = found.session;
    return [
      el("h3", "", t(verdicts[found.part])),
      el("p", "sub", (s.end ? fill("About the stream from {time}", { time: when(s.start) }) : t("About the current stream")) + " · " + quality(s)),
      s.route ? el("p", "sub", connection(s.route)) : null,
      el("div", "parts", ...found.checks.map(c => el("div", "part",
        el("span", "tick" + (c.level === "ok" ? c.id === "stream.device" ? " unknown" : "" : " bad"), c.level !== "ok" ? "!" : c.id === "stream.device" ? "?" : "✓"),
        el("div", "", el("div", "name", t(partNames[c.id])), el("div", "", fill(c.summaryText, c.args || {})),
          c.fixText ? el("div", "sub", fill(c.fixText, c.args || {})) : null)))),
      s.route && s.route.relay && now().detour ? el("div", "foot", again(), button("Show me how", "", "help", () => openHelp(now()))) : again(),
    ];
  });
  look();
}

/* Help for a device that has no direct connection */

// offered says that the owner has seen the help with what a device lacks now.
const offered = d => !!d.help && d.help.detour === d.detour.why;

// detours are the devices to show help for. What is missing at home is the same
// for all of them, so one is enough.
const detours = () => (devices || []).filter(d => d.detour && !(offered(d) && d.help.hidden))
  .filter((d, i, all) => d.detour.why !== "home" || all.findIndex(x => x.detour.why === "home") === i);

// answerHelp saves that the owner was offered help, and whether to hide it.
const answerHelp = (d, hidden) => Promise.all(devices.filter(x => x.detour && x.detour.why === d.detour.why && (x.id === d.id || x.detour.why === "home"))
  .map(x => post("/v1/devices/" + encodeURIComponent(x.id) + "/help", { detour: x.detour.why, hidden })));

// offerHelp opens the help by itself, once. A phone with a key only gets the card,
// because its way may just take a moment to open after the PC started.
function offerHelp() {
  if (sheet || offline || place.page !== "home" || !status || !status.engine || status.locked) return;
  const d = detours().find(d => !offered(d) && !d.line);
  if (!d) return;
  openHelp(d);
  answerHelp(d, false).catch(() => {});
}

// told is the version whose news this page has shown.
let told = "";

// offerNews shows once what an update brought.
function offerNews() {
  const news = (status || {}).news;
  if (!news || news.version === told || sheet || offline || updating || alone() || ["add", "control"].includes(place.page)) return;
  told = news.version;
  openSheet(fill("New in {name} {version}", { name: "Orrery", version: news.version }), () => [
    ...news.groups.map(g => el("section", "news", el("h3", "", t(g.title)), el("ul", "", ...g.lines.map(line => el("li", "", t(line)))))),
    el("div", "foot", outside("releases", "All changes"), button("Got it", "", "news read", closeSheet))]);
  document.getElementById("sheet-close").hidden = true;
  post("/v1/news").catch(() => {});
}

// noAddress is what a phone with a key lacks.
const noAddress = say("To let a phone in from outside, your home needs a public address. This PC has no public IPv6 address, and the router reported no public IPv4 address.");

const helpCard = d => el("div", "card notice", wide(row(
  fill(d.line ? say("{name} cannot get in from outside right now") : say("{name} went over a relay last time, which is slower"), { name: d.name }),
  t(d.line ? noAddress : d.detour.why === "home" ? homeNow().off ? say("IPv6 is turned off on this PC.") : say("The network at home gave this PC no public IPv6 address.")
    : d.detour.v6 === false ? say("The network it was on has no IPv6.") : say("The network it was on most likely blocks direct connections.")),
  button("Not now", "quiet", "no help " + d.id, () => tried(answerHelp(d, true)).then(load)), button("Show me how", "", "help " + d.id, () => openHelp(d)))));

const noWay = say("your internet connection does not let anyone reach this PC from outside. Use Tailscale instead, which works everywhere");

// homeNow is what this PC knows about its own network, and lineWay how phones with
// a key of their own reach it.
const homeNow = () => status.home || {};
const lineWay = () => (status.line || {}).way || {};

// openHelp leads through what a device lacks for a direct connection, one thing on
// each page. why is "home" without IPv6 there, "router" if that lets a phone's key
// not through, and "there" for the network that the device is on. A dialog that was
// open comes back afterwards, with instead as its way without all this.
function openHelp(d, why = d.detour.why, instead) {
  const before = sheet, router = why === "router", what = router ? "UPnP" : "IPv6", keyed = !!d.line || !!instead, name = { name: d.name };
  const v6 = (d.detour || {}).v6; // undefined if nobody knows
  const now = () => (devices || []).find(x => x.id === d.id) || d;
  const inside = () => !!(now().line || {}).seen;
  const fixed = () => router ? lineWay().open || inside() : why === "home" && homeNow().v6;
  const leave = () => {
    if (!before) return closeSheet();
    if (line.error) line = {};
    openSheet(before.title, before.build);
  };
  const turn = next => () => {
    at = next;
    arrive("#sheet");
    document.getElementById("sheet-body").scrollTop = 0;
  };
  const other = instead && button("Use Tailscale instead", "quiet", "use tailscale", () => { leave(); instead(); });
  const part = (level, name, sub) => el("div", "part", el("span", "tick" + level, { "": "✓", " bad": "!", " unknown": "?" }[level]),
    el("div", "", el("div", "name", name), el("div", "sub", t(sub))));
  const parts = () => el("div", "card parts",
    off ? part(" bad", t("This PC"), say("IPv6 is turned off in Windows")) : part("", t("This PC"), say("IPv6 is on in Windows")),
    keyed ? null : v6 ? part("", d.name, say("It had a public IPv6 address"))
      : v6 === false ? part(" bad", d.name, say("The network it was on gave it no public IPv6 address")) : part(" unknown", d.name, say("Not known if it had a public IPv6 address")),
    homeNow().v6 ? part("", t("Home network"), say("It gave this PC a public IPv6 address"))
      : off ? part(" unknown", t("Home network"), say("Known once IPv6 is on in Windows")) : part(" bad", t("Home network"), say("It gave this PC no public IPv6 address")));
  const watch = () => watching(router ? say("Checking. The next page opens once the router lets the phone in.")
    : off ? say("Checking. The next page opens once IPv6 is on in Windows.") : say("Checking. The next page opens once this PC has a public IPv6 address."));
  const askAI = () => button("Can’t find it? Ask an AI", "quiet", "help ai", turn("ai"));
  const text = () => router ? fill("I want to connect to my PC at home with AmneziaWG when I am out, but the router blocks it. First ask me for the models of my router and my modem, then guide me to let UDP port {port} ({family}) through to this PC, and nothing else.", { port: lineWay().port, family: lineWay().v6 ? "IPv6" : "IPv4" })
    : t(off ? say("IPv6 is turned off for the network connection that my Windows PC uses. Please guide me to turn it on.")
      : say("I want to connect directly to my PC at home over IPv6 when I am out, but the router gives the PC no public IPv6 address. First ask me for the models of my router and my modem, then guide me to turn on IPv6. It is done once the PC has an IPv6 address that starts with 2. If my provider has no IPv6, check with me whether I can get a public IPv4 address and turn on UPnP."));
  const pages = {
    start: () => [keyed ? fill("{name} cannot get in from outside right now", name) : t("The connection went over a relay"),
      keyed ? t(noAddress) : fill("{name} and this PC could not connect directly. The data went over a Tailscale relay server, which is slower. A direct connection over IPv6 needs three things:", name),
      [parts()], button("Not now", "quiet", "help later", leave), button("Show me how", "", "help next", turn("switch"))],
    switch: () => off && !router ? [t("Turn on IPv6 in Windows"), t("It is turned off for the network connection that this PC uses."), [steps([
      [t("On this PC, press Windows + R, type “ncpa.cpl” and press Enter."), []],
      [t("Right-click the network that you use and choose “Properties”."), []],
      [t("Tick the entry with “TCP/IPv6” in its name and choose “OK”."), []]]), watch()], askAI()]
      : [fill("Turn on {what} in the router", { what }), t(router ? say("The router blocks connections from outside. With UPnP, Orrery can ask it to open only the one port that the phone needs.")
        : say("Without it, the router gives this PC no public IPv6 address.")), [steps([
        [t(onHost ? say("Go to the router’s settings.") : say("Connect to the Wi-Fi at home, then go to the router’s settings.")),
          [routerButton(), el("p", "sub", t("If it asks for a password, try the one of your Wi-Fi first. Or look at the label under the router."))]],
        [fill("Find “{what}”, turn it on and save.", { what }), []]]), watch()], askAI()],
    ai: () => [t("Ask an AI"), t(off && !router ? say("Send this text to the AI you like to use. It tells you step by step what to press.")
      : say("Send this text to the AI you like to use. It asks for the model of your router and then tells you step by step what to press.")), [
      copyBox(text() + gap + t("Tell me one step at a time. I will send you screenshots, so remind me to cover passwords. Never let me turn off a firewall or turn on DMZ."), "words", say("Copy this text")),
      router ? watching(say("Then turn off Wi-Fi on the phone and turn on AmneziaWG. The next page appears once the phone gets through.")) : watch()],
      router ? other : off ? null : button("Still no IPv6? Ask your provider", "quiet", "help call", turn("call"))],
    call: () => [t("Ask your provider for IPv6"), t("Some providers only turn on IPv6 when you ask. Call yours and read this out:"), [
      inMainlandChina ? el("p", "name", t("China Telecom 10000 · China Unicom 10010 · China Mobile 10086")) : null,
      el("p", "exact words", t("Hello, my internet at home has no IPv6. Please turn it on for me.")), watch(),
      el("p", "sub", t(keyed ? say("Without IPv6, the phone only gets in at home.")
        : say("Without IPv6, everything still works, but over the relay. On a slow network, Orrery lowers the quality by itself, so that the picture keeps moving.")))],
      other || button("Leave it for now", "quiet", "help later", leave)],
    fixed: () => [t(router ? say("The router lets the phone in") : say("IPv6 is on")),
      inside() ? t("The phone got through. It now works away from home, too.") : router ? t("You can go on with the phone now.")
        : keyed ? t("This PC has a public IPv6 address now. You can go on with the phone.")
        : fill(v6 ? say("{name} and this PC both have public IPv6 addresses now. Next time you are out, they connect directly, without the relay.")
          : say("This PC has a public IPv6 address now. {name} connects directly once the network it is on has IPv6, too. Mobile data usually has it."), name),
      router ? [] : [parts()], el("span"), button("Done", "", "help done", leave)],
    there: () => [t("Try another network"), fill(v6 ? say("This PC and {name} both had public IPv6 addresses, but the data still went over a Tailscale relay server, which is slower. Most likely the network that {name} was on blocks UDP, which a direct connection needs.")
      : v6 === false ? say("This PC has a public IPv6 address, but the network that {name} was on has no IPv6. So the data went over a Tailscale relay server, which is slower.")
      : say("This PC has a public IPv6 address. Most likely the network that {name} was on has no IPv6 or blocks UDP. So the data went over a Tailscale relay server, which is slower."), name), [el("div", "card",
      ...(d.type === "phone" ? [row(t("On Wi-Fi"), t("Turn off Wi-Fi on the phone and connect again with mobile data.")), row(t("On mobile data"), t("Connect again over another Wi-Fi."))]
        : [v6 ? null : row(t("Your own router there"), t("Turn on IPv6 in its settings.")), row(t("A network of someone else"), t("Try it with the hotspot of a phone."))]))],
      el("span"), button("Got it", "", "help done", () => { leave(); tried(answerHelp(d, true)).then(load); })],
  };
  // Without UPnP for IPv6, which few routers have, only a rule in the router helps.
  let at = why === "there" ? "there" : router && lineWay().v6 ? "ai" : before ? "switch" : "start";
  let off = !!homeNow().off;
  openSheet(keyed ? t("Use it away from home") : fill("Connect {name} directly", name), () => {
    if (off !== !!homeNow().off) { // the next switch is another one
      off = !off;
      if (at === "ai" && !router) at = "switch";
    }
    if (at !== "fixed" && fixed()) {
      at = "fixed";
      setTimeout(turn(at));
    }
    const [title, lead, body, ...foot] = pages[at]();
    return [el("div", "wizard", el("h1", "", title), el("p", "lead", lead), el("div", "stack gap", ...body), el("div", "foot", ...foot.filter(Boolean)))];
  });
}

// routerButton opens the router's own page, if Orrery knows where that is.
function routerButton() {
  links.router = homeNow().router;
  return links.router ? outside("router", say("Open the router’s settings"), "") : null;
}

function screenSection(d) {
  const slow = row(t("Slow or choppy?"), t("Find out if it is this PC, the network or the device."), button("Find out", "quiet", "diagnose", () => openDiagnosis(d)));
  const leave = row(t("How to leave the stream"), t(leaving[d.type] || leaving.tv));
  const touch = d.type === "phone" && (d.role === "mobile" || d.role === "pc") ? touchHelp(d.role === "pc") : null;
  const manage = d.type === "phone" ? manageRow(d) : null;
  if (d.screen === undefined) return [el("h2", "", t("While streaming")), el("div", "card", sharpRow(d), slow, leave, touch, manage)];
  const now = d.screen || status.screen, main = now === "extend", chosen = now === "beside" ? "extend" : now;
  const show = screen => change(d, "screen", { screen });
  return [
    el("h2", "", t("How you see this PC on it")),
    options(say("How you see this PC on it"), screens, Object.keys(screens), chosen, screen => { if (screen !== chosen || !d.screen) show(screen === "extend" && d.role === "monitor" ? "beside" : screen); }),
    d.active ? el("p", "sub", t("A change takes effect the next time it connects.")) : null,
    el("div", "card", chosen === "extend" ? switchRow("main screen", say("Use it as the main screen"), t("New windows open on this device. When this is off, they open on the PC’s own screens."), main, on => show(on ? "extend" : "beside")) : null,
      sharpRow(d), slow, leave, touch, manage,
      d.type === "pc" && d.role === "pc" && chosen === "extend" ? row(t("See the PC’s other screen"),
        t("While streaming, press Ctrl + Alt + Shift + F1 for the first screen and F2 for the second. On a Mac, Alt is Option.")) : null),
  ];
}

async function change(d, what, body) {
  const ok = await tried(post("/v1/devices/" + encodeURIComponent(d.id) + "/" + what, body));
  await load();
  return ok;
}

// blocked reports whether a device has to be let in again by itself.
const blocked = d => ended(d) || !d.enabled && !status.locked;

// untilRow says how long a device may connect.
const untilRow = d => row(t("How long it can connect"),
  ended(d) ? fill("Its time was up {time}. It cannot connect.", { time: when(d.until) })
    : blocked(d) ? t("It cannot connect.")
    : d.until ? cap(fill("until {time}", { time: when(d.until) })) + "." : t("Always."),
  button(blocked(d) ? "Let it in again" : "Change", "quiet", "until", () => chooseUntil(d)));

// chooseUntil sets when a device's access ends, such as a guest's.
function chooseUntil(d) {
  const set = async until => { closeSheet(); await change(d, "until", { until: until && until.toISOString() }); };
  const hours = n => () => set(new Date(Date.now() + n * 3600e3));
  const input = el("input");
  input.type = "datetime-local";
  // The field takes local time, without a zone.
  const local = at => new Date(at - at.getTimezoneOffset() * 60e3).toISOString().slice(0, 16);
  input.min = local(new Date());
  input.max = local(new Date(Date.now() + 365 * 24 * 3600e3));
  input.value = local(new Date(d.until && !ended(d) ? d.until : Date.now() + 3 * 3600e3));
  const form = formOf("until", () => { if (input.value) set(new Date(input.value)); }, el("label", "field", t("Or until"), input), el("button", "btn", t("Set")));
  openSheet(fill("How long can {name} connect?", { name: d.name }), () => [
    el("p", "sub", t("When the time is up, Orrery disconnects it. It cannot connect again until you let it in.")),
    el("div", "presets", button("2 hours", "quiet", "until 2", hours(2)), button("1 day", "quiet", "until 24", hours(24)),
      button("1 week", "quiet", "until 168", hours(168)), button("Always", "quiet", "until always", () => set(null))),
    form]);
}

function rename(d) {
  const input = el("input");
  input.maxLength = 64;
  input.value = d.name;
  const message = el("p", "fail");
  const form = formOf("stack gap", async () => {
    try {
      await post("/v1/devices/" + encodeURIComponent(d.id) + "/name", { name: input.value.trim() });
    } catch (e) {
      message.textContent = sentence(e.message);
      return;
    }
    closeSheet();
    await load();
  }, el("label", "field", t("New name"), input), message, el("div", "foot", button("Cancel", "quiet", "rename no", closeSheet), el("button", "btn", t("Save"))));
  openSheet(fill("Rename {name}", { name: d.name }), () => [form]);
  input.select();
}

/* Adding a device */

const types = {
  tv: [say("TV"), say("Google TV, Android TV or Apple TV"), say("Living room TV"), say("Enter the 4 digits on the TV")],
  phone: [say("Phone or tablet"), say("iPhone, iPad or Android"), say("My phone"), say("Enter the 4 digits on the phone")],
  pc: [say("Another PC"), say("Windows, Mac or Linux"), say("Laptop"), say("Enter the 4 digits on the other PC")],
};

// pinPage is the step of adding a device that asks for its digits.
const pinPage = 4;

// away says that the device being added is on another network than this PC.
let adding = { type: "tv", role: "monitor", away: false };

function startAdding() {
  adding = { type: "tv", role: "monitor", away: false };
  phone = appStore = "";
  foreign = false;
  // This PC may have another address since the page was opened.
  hostAddress = "";
  load();
  go({ page: "add", step: 1 });
}

function wizard(step, title, lead, body, foot, all = 5) {
  const progress = el("div", "progress", ...Array.from({ length: all }, (_, i) => el("i", i < step ? "on" : "")));
  progress.setAttribute("role", "img");
  progress.setAttribute("aria-label", fill("Step {n} of {all}", { n: step, all }));
  return [el("div", "wizard", progress, el("h1", "", title), lead ? el("p", "lead", lead) : null, ...body, foot ? el("div", "foot", ...foot) : null)];
}

function add() {
  const step = place.step, to = n => () => go({ page: "add", step: n });
  if (step === 2) return placeStep(to);
  if (!status) return [hero(t("Connecting…"), "")];
  if (step === 3) return installStep();
  if (step === pinPage) return pinStep(() => go({ page: "add", step: 3, part: installPages().at(-1) }));
  if (step === 5) {
    return wizard(5, t("Connected"), t("Go back to Moonlight and choose Desktop. You will see this PC."),
      [displayNote(), el("div", "card", row(t("Get a sharper picture"), t(adding.away ? "Moonlight doesn't start with its sharpest picture. In its settings, try 1080p. Away from home, 4K needs a very fast connection."
        : "Moonlight doesn't start with its sharpest picture. In its settings, choose the resolution and the frame rate that the screen has.")),
      row(t("How to leave the stream"), t(leaving[adding.type])), adding.type === "phone" ? touchHelp(false) : null),
        adding.type === "phone" && onHost && !lineFits() ? el("div", "card", manageRow()) : null, doneCard(), guestCard(), sleepNote(), adding.away ? restartNote() : null],
      [button("Add another", "quiet", "wizard again", startAdding), button("Done", "", "wizard done", () => go({ page: "home" }))]);
  }
  return wizard(1, t("What do you want to add?"), "", [el("div", "stack", ...Object.entries(types).map(([type, [name, text]]) =>
    pictured("choice", "type " + type, () => { adding.type = type; go({ page: "add", step: 2 }); }, type, t(name), [t(text)])))],
    [button("Cancel", "quiet", "wizard back", () => go({ page: "home" }))]);
}

const bigChoice = (id, act, shape, name, text) => pictured("choice place", id, act, shape, t(name), [t(text)]);

// placeStep asks for the network of the device, which decides how it finds
// this PC.
function placeStep(to) {
  const choice = (away, ...shown) => bigChoice("place " + away, () => { adding.away = away; go({ page: "add", step: 3, part: installPages()[0] }); }, ...shown);
  return wizard(2, t("Is it on the same Wi-Fi as this PC?"), t("This decides how the two find each other."), [el("div", "stack",
    choice(false, "house", say("Yes, the same Wi-Fi"), say("The easiest way. This PC may also use a cable, as long as both are on the same router. The guest Wi-Fi does not count.")),
    choice(true, "globe", say("No, it is somewhere else"), say("For example a TV in another home, or a phone while you are out.")))],
    [button("Back", "quiet", "wizard back", to(1))]);
}

// installPages are the pages of the step that brings the apps to a new device.
function installPages() {
  const { type, away } = adding;
  if (type === "tv") return [...herePage(type, place.part), away ? "both" : "moonlight"];
  const ask = type === "phone" ? questions(away) : [];
  if (away && type === "phone" && lineFits()) return [...ask, "wifi"];
  return [...ask, ...(away ? herePage(type, place.part) : []), "moonlight", ...(away ? ["tailscale"] : [])];
}

function installStep() {
  const { type } = adding, now = installPages(), at = now.includes(place.part) ? place.part : now[0];
  const move = by => {
    const names = installPages(), n = names.indexOf(at) + by;
    if (at === "wifi" && by > 0) {
      adding.away = false;
      return go({ page: "add", step: 3, part: "moonlight" });
    }
    go(n < 0 ? { page: "add", step: 2 } : n < names.length ? { page: "add", step: 3, part: names[n] } : { page: "add", step: pinPage });
  };
  const useTailscale = () => { foreign = true; go({ page: "add", step: 3, part: firstOpen(installPages()) }); };
  const [title, lead, body, next, ready = true] = guide[at](type, null, () => move(1), useTailscale);
  return wizard(3, title, lead, [el("div", "stack gap", ...body, ...(at === "tailscale" || at === "both" ? elsewhereNotes() : []))],
    [button("Back", "quiet", "wizard back", () => move(-1)), next ? unless(!ready, button(next, "", "wizard next", () => move(1))) : null]);
}

/* Bringing the apps to a device, one page for each thing */

// There is no Google Play in mainland China, and its App Store lacks Tailscale.
// The clock only tells what to show first.
const inMainlandChina = ["Asia/Shanghai", "Asia/Urumqi"].includes(Intl.DateTimeFormat().resolvedOptions().timeZone);

// phone is the kind of phone, and appStore the region of an iPhone's App Store,
// once the owner said it.
let phone = "", appStore = "";

// googlePlay says that an Android phone gets the apps there.
let googlePlay = !inMainlandChina;
// mirror says that it gets Moonlight from F-Droid's mirror in mainland China.
let mirror = false;

// foreign says that an iPhone from mainland China gets Tailscale with an Apple
// account from another region.
let foreign = false;

// questions are the pages that ask what to show after them. The App Store only
// matters away from home.
const questions = away => away && phone === "iphone" ? ["kind", "region"] : ["kind"];

// firstOpen is the first page that the owner did not answer yet.
const firstOpen = pages => pages.find(p => p === "kind" ? !phone : p === "region" ? !appStore : true);

// lineFits is whether a phone does without Tailscale.
const lineFits = () => status.line && phone === "iphone" && appStore === "mainland" && !foreign;

// herePage is there if this PC needs something first. It stays while it is shown.
const herePage = (type, shown) => shown === "here" || !tailnetAddress() || mobileDataStep(type).length ? ["here"] : [];

// guide has the pages. Each returns its title, a line about it, the rest and what
// the button that goes on says, unless a choice does that, and whether it may.
const guide = {
  kind(type, d, next) {
    const choice = (kind, ...shown) => bigChoice("kind " + kind, () => { phone = kind; next(); }, "phone", ...shown);
    return [t("Which phone is it?"), "", [el("div", "stack",
      choice("android", say("Android"), say("The apps come from Google Play or straight from their makers.")),
      choice("iphone", say("iPhone or iPad"), say("The apps come from the App Store.")))]];
  },
  region(type, d, next) {
    const choice = (region, ...shown) => bigChoice("region " + region, () => { appStore = region; foreign = false; next(); }, ...shown);
    const choices = [
      choice("elsewhere", "globe", say("Outside mainland China"), say("It has Tailscale, a free app.")),
      choice("mainland", "pin", say("Mainland China"), say("It has AmneziaWG instead of Tailscale. It is free, too."))];
    return [t("Which region is the iPhone’s App Store from?"), "", [el("div", "stack", ...inMainlandChina ? choices.reverse() : choices)]];
  },
  wifi: (type, d, next, useTailscale) => [t("Connect the iPhone to this Wi-Fi first"),
    t("Add it here once. Orrery then sets it up for away from home with AmneziaWG, a free app from the App Store in mainland China."),
    [otherAccount(useTailscale)], say("Continue")],
  moonlight: type => type === "tv"
    ? [t("Install Moonlight on the TV"), t("On the TV, open Google Play, search for Moonlight and install Moonlight Game Streaming. On Apple TV, use the App Store. It turns the TV into a screen for this PC."),
      [noStore("moonlight")], say("It's installed")]
    : [t("Install Moonlight"), type === "phone" && phone === "android" && !googlePlay ? "" : t(type === "phone" ? "Scan this with the phone’s camera, or search for Moonlight in its app store. It turns the phone into a screen for this PC."
      : "On the other computer, open this address and install Moonlight. It turns that computer into a screen for this one."), getApp(type, "moonlight"), say("It's installed")],
  here: type => [t("Get this PC ready"), t("Tailscale is a free app that joins your own devices into one private network. You set it up once for each device."),
    [steps([tailscaleStep(), ...mobileDataStep(type)])], say("Continue"), !!tailnetAddress()],
  tailscale: type => [t("Install Tailscale"), signInDevice(), [...getApp(type, "tailscale"), onlineNow()], say("It's installed")],
  both: () => [t("Install two free apps on it"), t("Moonlight shows this PC. Tailscale joins the two over the internet, encrypted, and only for your own devices."), [steps([
    [t("On the TV, search its app store for Moonlight Game Streaming and for Tailscale, and install both."), [noStore("moonlight", "tailscale")]],
    [signIn(say("Open Tailscale on the TV and sign in with the same account: {owner}. Allow the VPN when it asks.")), [onlineNow()]],
  ])], say("It's installed")],
  address: type => [t("Add this PC in Moonlight"), "", [steps(addressSteps(type))], say("Continue")],
  done: type => [t("That’s it"), t("From then on there is nothing to switch. Away from home, Tailscale has to be on."), [
    sleepNote(),
    restartNote(),
    phone === "iphone" && type === "phone" ? el("p", "sub", t("On an iPhone, turn on VPN On Demand in the Tailscale app's settings so it connects by itself.")) : null,
    type === "pc" ? null : oneVPN("Tailscale"),
    type === "phone" ? el("p", "sub", t(streamFails)) : null,
  ], say("Done")],
  amneziawg: (type, d, next, useTailscale) => [t("Install AmneziaWG"), t("It connects the phone straight to this PC, encrypted. It is free."),
    [store("amneziawg", "App Store"), otherAccount(useTailscale)], say("It's installed")],
  code: codePage,
  enter: () => [t("Add this PC in Moonlight"), t("Open Moonlight on the device, choose + (Add PC) and enter this address:"),
    [el("p", "exact big", forMoonlight((line.code || {}).address) || "")], say("Continue")],
  attempt: (type, d, next, useTailscale) => d.line && d.line.seen
    ? [t("That’s it"), t("The phone got through. It now works away from home, too."), [el("p", "", t(leaveHome)), oneVPN("AmneziaWG"), lineLimits(),
      onHost && !d.line.page ? button("Manage Orrery from this phone", "quiet", "line page", () => openPhonePage(d)) : null], say("Done")]
    : [t("Try it now"), t("Turn off Wi-Fi on the phone and turn on AmneziaWG. A tick appears here once the phone gets through."),
      [lineLimits(), ...(lineWay().open === false ? [el("p", "sub", t("No tick after a minute? Then the router at home does not let the phone in yet.")), button("Show me how", "quiet", "help", () => openHelp(d, "router", useTailscale))]
        : [el("p", "sub", t("No tick after a minute? Then it does not work with your internet connection."))]), button("Use Tailscale instead", "quiet", "use tailscale", useTailscale)], say("Done")],
};

const otherAccount = act => button("I have an Apple account from another region", "quiet", "foreign", act);

// store leads to an app's own page in the app store of that name.
const store = (key, name) => el("div", "scan", qrCode(key), outside(key, name));

// getApp shows how a device gets an app.
function getApp(type, app) {
  if (type !== "phone") return [scan(app, type)];
  if (phone === "iphone") return appStore === "mainland" && app === "tailscale" ? otherAppStore() : [store(app + "-iphone", "App Store")];
  const other = button(googlePlay ? "Not in the phone’s app store?" : "Use Google Play instead", "quiet", "google play", () => { googlePlay = !googlePlay; draw(); });
  if (googlePlay) return [store(app + "-android", "Google Play"), other];
  if (app !== "moonlight" || !inMainlandChina) return [...androidFile(app), other];
  return [...androidFile(app, mirror),
    el("div", "actions", button(mirror ? "Use the makers’ own file" : "Download not starting?", "quiet", "mirror", () => { mirror = !mirror; draw(); }), other)];
}

const download = (app, from = "apk") => outside(app + "-" + from, app === "moonlight" ? say("Download Moonlight") : say("Download Tailscale"));

const androidFile = (app, mirror) => [
  el("p", "sub", mirror ? t("This is the same Moonlight, built from its public source code by F-Droid, the open app store. It comes from a server of Nanjing University. Open the file on the phone and allow the installation if Android asks.")
    : fill("This is {app} for Android, straight from its makers. Open the file on the phone and allow the installation if Android asks.", { app: cap(app) })),
  el("div", "scan", qrCode(app + (mirror ? "-mirror" : "-apk")), download(app, mirror ? "mirror" : "apk"))];

const otherAppStore = () => [
  el("p", "sub", t("The App Store in mainland China does not have Tailscale. An iPhone gets it with an Apple account from another region, which it needs only for the App Store. iCloud stays as it is.")),
  steps([
    [t("In the iPhone’s Settings, tap your name, then Media & Purchases, and sign out there."), []],
    [t("Open the App Store, sign in with the account from the other region and install Tailscale."), [store("tailscale-iphone", "App Store"), outside("apple-account", say("Create an Apple account"))]],
    [t("Then go back to your own account in the App Store. Tailscale stays, and only its updates need the other account again."), []],
  ])];

// noStore helps with a TV whose app store does not have the apps.
function noStore(...apps) {
  const help = el("details", "", el("summary", "", t("Not in the TV’s app store?")), el("div", "stack",
    el("p", "sub", t("An Android TV without Google Play takes the app from a USB stick: download it here from its makers, copy it to the stick and open it on the TV. The TV may ask you to allow apps from unknown sources.")),
    el("div", "scan", ...apps.map(app => download(app))),
    apps.includes("moonlight") ? el("p", "sub", t("Samsung and LG TVs do not have Moonlight. Connect a player with Google TV or Apple TV to the TV, and install it on that.")) : null));
  help.open = inMainlandChina;
  return help;
}

const signIn = text => fill(text, { owner: (status.tailnet || {}).ownerLogin || t("the one on this PC") });
const signInDevice = () => signIn(say("On the device, install Tailscale and sign in with the same account: {owner}. Allow the VPN when it asks."));

function onlineNow() {
  const names = ((status.tailnet || {}).devices || []).filter(d => d.online).map(d => d.name).join(", ");
  return names ? el("p", "sub", fill("Connected now: {names}", { names })) : null;
}

// elsewhereNotes come before the digits of a device on another network.
const elsewhereNotes = () => [
  el("details", "", el("summary", "", t("Does it belong to someone else?")), el("div", "stack", el("p", "sub", t("They use a Tailscale account of their own. Never sign in to yours on their device.")),
    steps([
      [t("Open your list of machines in Tailscale. Find this PC, open its ⋯ menu and choose Share."), [outside("tailscale-share", "Open Tailscale")]],
      [t("Send them the link. They open it, accept, and sign in to Tailscale on their device."), []],
      [t("Then go on here. They tell you the 4 digits."), []],
    ]),
    el("p", "sub", t("They only reach this PC, not your other devices. Set a time for them at the end, if you like.")))),
  // The digits show up on the device, which may be far from this PC.
  onHost ? el("div", "card notice", row(t("Will you be next to the device, not this PC?"),
    t("The next step shows digits on the device and asks for them here. Open this page on your phone and continue there."),
    button("Show me how", "quiet", "page steps", showPageSteps))) : null,
];

// guestCard offers to limit the time of a device that was just added. A TV is
// hardly ever a guest's.
function guestCard() {
  const d = (devices || []).find(x => x.name === adding.name);
  if (!d || adding.type === "tv") return null;
  return el("div", "card", row(t("Is this for a guest?"), d.until ? cap(fill("until {time}", { time: when(d.until) })) + "." : t("Choose when its access ends. Orrery then disconnects it automatically."),
    button(d.until ? "Change" : "Set a time", "quiet", "until", () => chooseUntil(d))));
}

function doneCard() {
  const d = (devices || []).find(x => x.name === adding.name);
  if (adding.away) return el("div", "card", row(t("Keep Tailscale on"), t("The device reaches this PC through it. If it ever joins the same Wi-Fi as this PC, it also works without Tailscale.")),
    adding.type === "pc" ? null : el("div", "stack", oneVPN("Tailscale"), adding.type === "phone" ? el("p", "sub", t(streamFails)) : null));
  // A TV usually stays where it is. Its own page offers the rest.
  if (adding.type === "tv") return null;
  return el("div", "card", row(t("Also use it away from home?"),
    t("It works at home now. Orrery can also set it up for when you are out. Do this once, before you leave home."), awayButton("quiet", adding.type, d)),
    el("p", "sub", t("You can also do this later from the device’s own page.")));
}

const failing = id => (checks || []).find(c => c.id === id && c.level !== "ok");

// note shows what a check found, if that is a problem.
function note(id, view) {
  const c = failing(id);
  return c ? el("div", "card notice", row(...view(fill(c.summaryText, c.args || {})))) : null;
}

// displayNote reminds that the virtual display of a new engine works after a
// restart.
const displayNote = () => note("engine.virtual-display", text => [t("Restart this PC once"), text]);

// sleepNote warns that this PC goes to sleep, which looks to a device as if it
// were broken.
const sleepNote = () => note("host.sleep", text => [text, t(awakeText), awakeButton()]);

// restartNote warns that a restart cuts this PC off from outside.
const restartNote = () => note("tailscale.unattended", text => [text, t(unattendedText), unattendedButton()]);

const unattendedText = say("Windows restarts by itself for updates, often at night. Tailscale can connect without anybody signing in.");

const unattendedButton = () => button("Turn it on", "", "unattended", async () => {
  await tried(post("/v1/tailscale/unattended"));
  await loadStatusPage();
});

const awakeText = say("Orrery can keep it awake. Its screens still turn off, and on battery it sleeps as usual.");

const awakeButton = () => button("Keep it awake", "", "awake", async () => {
  if (await tried(post("/v1/settings", { keepAwake: true }))) saved = null;
  await loadStatusPage();
});

// freeName adds a number to a name that another device already has.
function freeName(name) {
  const taken = new Set((devices || []).map(d => d.name.toLowerCase()));
  let free = name;
  for (let n = 2; taken.has(free.toLowerCase()); n++) free = name + " " + n;
  return free;
}

function pinStep(back) {
  const name = el("input");
  name.maxLength = 64;
  name.value = freeName(t(types[adding.type][2]));
  const boxes = [0, 1, 2, 3].map(i => {
    const input = el("input");
    input.inputMode = "numeric";
    input.autocomplete = "off";
    input.setAttribute("aria-label", fill("Digit {n}", { n: i + 1 }));
    const spread = ev => {
      // Wide digits are not final before Enter.
      if (ev.isComposing && /\D/.test(input.value)) return;
      // A paste or a phone keyboard can bring several digits at once.
      const digits = plain(input.value).replace(/\D/g, "").slice(0, 4 - i);
      input.value = "";
      [...digits].forEach((n, k) => { boxes[i + k].value = n; });
      if (digits) (boxes[i + digits.length] || name).focus();
    };
    input.addEventListener("input", spread);
    input.addEventListener("compositionend", ev => { if (/\D/.test(input.value)) spread(ev); });
    input.addEventListener("keydown", ev => { if (ev.key === "Backspace" && !input.value && i) boxes[i - 1].focus(); });
    input.addEventListener("focus", () => input.select());
    return input;
  });
  const connect = el("button", "btn", t("Connect"));
  const message = el("p", "fail");
  message.setAttribute("role", "alert");
  message.hidden = true;
  const fail = text => { message.textContent = text; message.hidden = !text; };
  let choose = null;
  if (adding.type === "pc") {
    choose = options(say("What it can do"), roles, ["monitor", "pc"], adding.role, (role, chosen) => {
      adding.role = role;
      for (const o of choose.children) o.setAttribute("aria-checked", String(o === chosen));
    });
  }
  const form = formOf("stack gap", async () => {
    const pin = boxes.map(b => b.value).join("");
    if (pin.length < 4) {
      fail(t("Enter all 4 digits."));
      boxes.find(b => !b.value).focus();
      return;
    }
    connect.disabled = true;
    connect.textContent = t("Connecting…");
    fail("");
    try {
      await post("/v1/devices/pair", { pin, name: name.value.trim(), type: adding.type, role: adding.type === "pc" ? adding.role : "" });
      await load();
      adding.name = name.value.trim();
      go({ page: "add", step: 5 });
    } catch (e) {
      fail(sentence(e.message));
      connect.disabled = false;
      connect.textContent = t("Connect");
      // Moonlight shows new digits for the next try.
      for (const b of boxes) b.value = "";
      boxes[0].focus();
    }
  }, el("fieldset", "pin", ...boxes), message, el("label", "field", t("Give it a name"), name), choose,
  el("details", "", el("summary", "", t("No digits on the screen?")), el("div", "stack", ...adding.away
    ? [el("p", "sub", t("Check that Tailscale is on and connected, both on the device and on this PC. Then choose this PC in Moonlight again."))]
    : [el("p", "sub", t("Check that both devices are connected to the same router and that neither uses the guest Wi-Fi. Then close Moonlight and open it again. If this PC does not show up, press + in Moonlight and enter this address:")),
      hostAddress ? el("p", "exact", forMoonlight(hostAddress)) : null])),
  el("div", "foot", button("Back", "quiet", "wizard back", back), connect));
  // Away from home there are steps to read first.
  if (!adding.away) setTimeout(() => boxes[0].focus());
  return wizard(pinPage, t(types[adding.type][3]), "", [
    adding.away ? steps([
      ...addressSteps(adding.type),
      [fill("Choose {host}. Enter the 4 digits it shows here.", { host: hostName() }), []],
    ]) : el("p", "lead", fill("Open Moonlight and choose {host}. It then shows 4 digits.", { host: hostName() })),
    adding.away ? null : el("p", "notice", t("Both must be on the same Wi-Fi or router now.")),
    form]);
}

/* Add-ons */

const findAddon = id => addons.addons.find(a => a.id === id);
const findDevice = id => (devices || []).find(d => d.id === id);
const isInstalled = (d, a) => (d.addons || []).includes(a.id);

function addonSection(d) {
  // Add-ons work on TVs; nothing is offered for the rest.
  if (d.type !== "tv" || !addons.addons.length) return [];
  const card = el("div", "card");
  if (!d.address) {
    card.append(row(t("Connect to this TV"), t("Add-ons can show you what the TV can do, or help you clean it up. They need Android TV or Google TV."),
      button("Connect", "quiet", "connect", () => openConnect(d))));
  } else {
    card.append(...addons.addons.filter(a => a.targets.some(target => matches(target, d.kind))).map(a => addonView(d, a)),
      el("div", "tool stack", row(t("Connection to the TV"), d.address, button("Check", "quiet", "check", () => connect(d, {})),
        button("Change", "quiet", "connect", () => openConnect(d))), ...outcome("connect " + d.id, () => [el("p", "live", t("Connected."))])));
  }
  return [el("h2", "", t("Add-ons for this TV")), card];
}

// matches follows a manifest's target pattern, where * is any text.
function matches(pattern, kind) {
  return new RegExp("^" + pattern.split("*").map(p => p.replace(/[^\w-]/g, "\\$&")).join(".*") + "$").test(kind || "");
}

const connect = (d, body) => follow("connect " + d.id, () => post("/v1/devices/" + encodeURIComponent(d.id) + "/connect", body)).then(load);

// openConnect finds the TV on the home network and connects to it.
function openConnect(d) {
  const key = "connect " + d.id;
  let found = null, error = "", last = {};
  const reach = address => { last = { address }; connect(d, last); };
  const look = async () => {
    found = null;
    error = "";
    work.delete(key);
    drawSheet();
    try {
      found = (await post("/v1/devices/find")).devices;
    } catch (e) {
      found = [];
      error = e.message;
    }
    drawSheet();
  };
  const input = el("input");
  input.placeholder = "192.168.1.20";
  const manual = formOf("stack", () => { input.blur(); reach(plain(input.value)); },
    el("label", "field", t("The address is in the TV's network settings. For a TV in another home, use the one its Tailscale app shows."), input), el("button", "btn quiet", t("Connect")));
  openSheet(fill("Connect to {name}", { name: d.name }), () => {
    const run = work.get(key);
    if (run) {
      return [...outcome(key, () => [el("p", "live", t("Connected. You can use add-ons on this TV now.")), button("Done", "", "connect done", closeSheet)]),
        run.state === "failed" ? el("div", "actions", button("Try again", "", "connect again", () => connect(d, last)), button("Look again", "quiet", "look", look)) : null];
    }
    if (!found) return [el("p", "", t("Looking for TVs on your home network…"))];
    return [
      error ? el("p", "fail", sentence(error)) : el("p", "", t(found.length ? "Which one is it?" : "No TV answered. Check that it is on and on the same network as this PC.")),
      ...found.map(f => pictured("choice", "found " + f.address, () => reach(f.address), "tv", f.name, [f.address])),
      found.length ? null : button("Look again", "quiet", "look", look),
      el("details", "", el("summary", "", t("Enter an address yourself")), manual),
    ];
  });
  look();
}

function addonView(d, a) {
  const installed = isInstalled(d, a), guided = !!a.guideText, key = d.id + " " + a.id, title = t(a.name) + " · " + d.name;
  const controls = el("div", "actions");
  const show = () => openSheet(title, () => startSteps(d.id, a.id));
  if (!installed) {
    controls.append(button("Get started", "quiet", "start " + a.id, async () => {
      // One that only reads needs no explaining first.
      if (guided || await setInstalled(d, a, true)) show();
    }));
  } else {
    if (guided) {
      controls.append(button("Hand it to your AI", "quiet", "start " + a.id, show));
    } else {
      const busy = (work.get(key) || {}).state === "running";
      controls.append(...buttonCommands(a).map(([name, c]) => unless(busy, button(c.title, "quiet", a.id + " " + name, () => runAddon(d, a, name, c)))));
    }
    controls.append(button("More", "quiet", "more " + a.id, () => openSheet(title, () => moreView(d.id, a.id))));
  }
  return el("div", "tool stack", row(t(a.name), t(a.description), controls), ...outcome(key, run => shortFacts(run, a, title)));
}

// moreView holds what is seldom needed, so that a device's page stays short.
function moreView(id, addonID) {
  const d = findDevice(id), a = findAddon(addonID);
  if (!d || !isInstalled(d, a)) return [el("p", "", t("This add-on is off."))];
  const changes = Object.values(a.commands).some(c => c.writes);
  return [
    el("div", "", ...buttonCommands(a).map(([name, c]) => row(t(c.title), "", button("Run", "quiet", "run " + name, () => runAddon(d, a, name, c)))),
      row(t("Stop using it"), changes ? t("The apps it turned off stay off. If you want them back, turn them on first.") : "",
        button("Turn off", "danger", "off", async () => { if (await setInstalled(d, a, false)) closeSheet(); }))),
    ...outcome(d.id + " " + a.id, run => [facts(run.result, knownFacts(run.result))]),
  ];
}

// buttonCommands lists the commands that need nothing filled in, those that
// only read first.
function buttonCommands(a) {
  return Object.entries(a.commands).filter(([, c]) => !Object.values(c.args || {}).some(x => x.required))
    .sort(([, x], [, y]) => !!x.writes - !!y.writes);
}

async function setInstalled(d, a, on) {
  const key = d.id + " " + a.id;
  let ok = true;
  try {
    await post("/v1/addons/" + (on ? "install" : "uninstall"), { addon: a.id, device: d.id });
    work.delete(key);
  } catch (e) {
    work.set(key, { state: "failed", error: e.message });
    ok = false;
  }
  await load();
  draw();
  return ok;
}

// runAddon runs a command. One that changes the device needs an approval, and
// the owner gives it by answering the question here.
function runAddon(d, a, command, c) {
  const start = () => follow(d.id + " " + a.id, async () => {
    const run = await post("/v1/addons/runs", { addon: a.id, command, device: d.id, reason: c.writes ? t("Chosen in the Orrery panel") : "" });
    return c.writes ? post("/v1/addons/runs/" + encodeURIComponent(run.id) + "/approve") : run;
  });
  if (c.writes) ask(fill("{title} on {name}?", { title: t(c.title), name: d.name }), t("This changes the TV."), c.title, start);
  else start();
}

// startSteps says what happens after the owner chooses an add-on: what they
// allowed, and the one thing to do next.
function startSteps(id, addonID) {
  const d = findDevice(id), a = findAddon(addonID);
  if (!d || !a) return [];
  const names = { addon: t(a.name), name: d.name }, on = isInstalled(d, a);
  const allowed = [fill("{addon} may now use {name}.", names), [], true];
  if (!a.guideText) {
    const [command, c] = buttonCommands(a)[0];
    return [steps([allowed, [t("Choose this to run it. You can run it again at any time."),
      [button(c.title, "", "sheet run", () => { closeSheet(); runAddon(d, a, command, c); })]]])];
  }
  const allow = [fill("Allow {addon} to use {name}. Nothing on it changes yet.", names), [
    el("p", "sub", t("Your AI will see this TV's model and its list of apps, and so will the company that runs the AI.")),
    button("Allow", "", "sheet allow", () => setInstalled(d, a, true))]];
  const prompt = fill(a.prompt, { device: d.name }) + "\n"
    + t("First run this command on this PC (in PowerShell, put & in front). It prints a guide. Follow it step by step, and explain every change to me before you ask for it.")
    + '\n\n"' + addons.program + '" addon guide ' + a.id + ' --device "' + d.name + '"';
  return [
    steps([
      on ? allowed : allow,
      [t("Copy this and paste it to the AI on your PC, such as Claude Code, Codex or Cursor:"), on ? [copyBox(prompt)] : []],
      [t("Your AI takes it from here. It asks what you use the TV for and explains what it suggests. Each change shows up on the Devices page, and nothing happens until you approve it.")],
    ]),
    on ? el("details", "", el("summary", "", t("My AI cannot run commands")), el("div", "stack",
      el("p", "sub", t("Connect it through MCP instead, with this program and argument:")), copyBox('"' + addons.program + '" mcp'))) : null,
  ];
}

function approvalCard(run) {
  const lines = Object.values(run.args || {}).flat();
  const decide = verb => post("/v1/addons/runs/" + encodeURIComponent(run.id) + "/" + verb);
  const approve = () => {
    const key = "approved " + run.id;
    openSheet(t(run.title) + " · " + run.device, () => outcome(key, done => [el("p", "live", t("It is done.")), facts(done.result, knownFacts(done.result))]));
    follow(key, () => decide("approve")).then(load);
  };
  const deny = () => tried(decide("deny")).then(load);
  // What will run is always in view: the reason is the AI's own words.
  return el("div", "card notice stack",
    el("div", "name", fill("Your AI asks: {title} on {name}?", { title: t(run.title), name: run.device })),
    el("p", "", run.reason),
    el("p", "sub", t("This is exactly what will run:")),
    el("pre", "exact", lines.length ? lines.join("\n") : t("Everything this add-on turned off")),
    el("div", "actions", button("Approve", "", "approve " + run.id, approve), button("Deny", "quiet", "deny " + run.id, deny)));
}

// outcome shows in a line or two where the run under key stands.
function outcome(key, done) {
  const run = work.get(key);
  if (!run) return [];
  const box = el("div", "stack");
  box.setAttribute("role", "status");
  if (run.state === "running") {
    const asking = /^Accept the debugging prompt/.test(run.progress || "");
    box.append(el("p", asking ? "name" : "sub", t(asking ? "Accept the debugging prompt on the TV" : "Working on it…")));
  } else if (run.state === "done") {
    box.append(...done(run));
  } else if (/no device answered/.test(run.error)) {
    box.append(el("p", "fail", t("The TV did not answer. Debugging may be off, or the TV has a new address.")),
      el("details", "", el("summary", "", t("How to turn on debugging on the TV")), steps([
        [t("Open Settings > System > About and press the build number 7 times.")],
        [t("Go back to System, open Developer options and turn on USB debugging.")],
        [t("Try again here, then accept the prompt that appears on the TV.")],
      ])),
      el("p", "sub", t("Turn USB debugging off again when you do not need add-ons.")));
  } else {
    // An add-on's own words come after its id.
    box.append(el("p", "fail", sentence((run.error || say("This did not finish.")).replace(/^[a-z0-9-]+\/[a-z0-9-]+: /, ""))));
  }
  return [box];
}

const factNames = {
  model: say("Model"), manufacturer: say("Maker"), androidVersion: say("Android version"), securityPatch: say("Security update"), chip: say("Chip"),
  memoryMB: say("Memory"), storageMB: say("Storage"), panel: say("Screen"), displayModes: say("Menu resolution"), hdr: say("HDR"), hardwareVideo: say("Hardware video decoding"),
  temperatures: say("Temperatures (°C)"), launcher: say("Home screen"), home: say("Home screen"), userApps: say("Apps you installed"), systemApps: say("Built-in apps"),
  disabledApps: say("Apps turned off"), topMemory: say("Most memory used"), missing: say("Could not be read"),
  ok: say("Everything works"), keyboard: say("Keyboard"), moonlight: say("Moonlight"), problems: say("Problems"), turnedOff: say("Turned off"), turnedOn: say("Turned back on"), gone: say("No longer installed"),
};
const shortLength = 4;
const knownFacts = result => Object.keys(result || {}).filter(k => factNames[k]);

// shortFacts shows the parts of a result that matter most and leaves the rest
// to the dialog, so that a page stays short whatever an add-on returns.
function shortFacts(run, a, title) {
  const all = knownFacts(run.result);
  const chosen = ((a.commands[run.command] || {}).summary || all).filter(k => all.includes(k)).slice(0, shortLength);
  return [facts(run.result, chosen), all.length > chosen.length
    ? button("Show everything", "quiet", "all " + a.id, () => openSheet(title, () => [facts(run.result, all)])) : ""];
}

const facts = (result, keys) => el("dl", "facts", ...keys.flatMap(key => [el("dt", "", t(factNames[key])), el("dd", "", fact(result[key]))]));

function fact(v) {
  if (v === true || v === false) return t(v ? "Yes" : "No");
  if (v === null || v === "" || (Array.isArray(v) && !v.length)) return t("None");
  if (typeof v !== "object") return String(v);
  if (Array.isArray(v)) {
    const lines = v.map(fact);
    if (lines.length <= 3) return lines.join(", ");
    return el("details", "", el("summary", "", fill("{n} in total", { n: lines.length })), el("div", "lines", ...lines.map(l => el("div", "", l))));
  }
  const gb = mb => (mb / 1024).toFixed(1) + " GB";
  if ("total" in v && "free" in v) return fill("{free} free of {total}", { free: gb(v.free), total: gb(v.total) });
  if ("mb" in v) return v.name + ", " + v.mb + " MB";
  if (v.package) return v.package + (v.backOn ? " (" + t("on again") + ")" : "");
  return Object.entries(v).map(([k, x]) => k + " " + x).join(", ");
}

/* Status */

// looked says that the checks have run once, and fresh that they ran since the
// owner came to the page.
let checks = null, sessions = null, checking = false, looked = false, fresh = false;

async function loadStatusPage() {
  if (checking) return;
  checking = true;
  draw();
  [checks, sessions] = await Promise.all([
    get("/v1/doctor").then(d => d.checks).catch(() => checks),
    get("/v1/sessions").then(d => d.sessions).catch(() => sessions),
  ]);
  checking = false;
  looked = fresh = true;
  draw();
}

function statusPage() {
  if (offline || !status) return home();
  if (!fresh) {
    if (!checking) setTimeout(loadStatusPage);
    return [hero(t("Checking…"), "")];
  }
  if (!checks) return [hero(t("That did not work"), "", button("Check again", "quiet", "check again", loadStatusPage))];
  const repair = [repairText(), onHost ? repairButton : null];
  // remedies are what this page offers in place of a check's own advice.
  const remedies = {
    "host.sleep": [t(awakeText), awakeButton],
    "engine.reachable": [t("If it does not start, restart this PC. If that does not help, run OrrerySetup again."), startButton],
    "engine.access": repair,
    // One repair is for both.
    "engine.admin-page": failing("engine.access") ? [""] : repair,
    "engine.mobile-data": [mobileDataText(), onHost ? mobileDataControl : null],
    "tailscale.installed": [t("Devices away from home connect through it."), onHost ? tailscaleControl : null],
    "tailscale.connected": [t("Devices away from home connect through it."), onHost && (status.tailnet || {}).installed ? tailscaleControl : null],
    "tailscale.unattended": [t(unattendedText), unattendedButton],
    "tailscale.expiry": [t("Tailscale signs every device out after a while. On its website, open the menu next to this PC and choose “Disable key expiry”."), () => outside("tailscale-share", "Open")],
  };
  const view = c => {
    const [text, offer] = c.level !== "ok" && remedies[c.id] || [c.fixText ? fill(c.fixText, c.args || {}) : ""];
    return el("div", offer ? "row two" : "row", el("div", "", el("div", "", c.id === "engine.reachable" && offer ? engineText() : fill(c.summaryText, c.args || {})), text ? el("div", "sub", text) : null),
      offer ? offer() : null,
      el("span", "tick small" + (c.level === "ok" ? "" : " bad"), c.level === "ok" ? "✓" : "!"));
  };
  const bad = checks.filter(c => c.level !== "ok"), good = checks.filter(c => c.level === "ok");
  const again = unless(checking, button("Check again", "quiet", "check again", loadStatusPage));
  const names = new Map((devices || []).map(d => [d.id, d.name]));
  return [
    el("div", "hero", el("span", "tick" + (bad.length ? " bad" : ""), bad.length ? "!" : "✓"),
      el("div", "", el("h1", "", t(bad.length ? "Something needs attention" : "Everything works")),
        el("p", "sub", checking ? t("Checking…") : fill("{n} things checked", { n: checks.length }))), el("div", "actions", again)),
    bad.length ? el("div", "card", ...bad.map(view)) : null,
    bad.length ? el("div", "space") : null,
    good.length ? el("div", "card", el("details", "", el("summary", "", t("See what was checked")), ...good.map(view))) : null,
    ...restartSection(),
    el("h2", "", t("Recent use")),
    el("div", "card", ...((sessions || []).length
      ? sessions.map(s => row(names.get(s.client) || s.name || t("A device"),
        s.end ? cap(when(s.start)) + " · " + lasted(s) : t("Streaming now") + " · " + fill("since {time}", { time: when(s.start) }), el("span", "sub", quality(s))))
      : [el("p", "sub", t("Nothing yet. Each time a device streams, it shows up here."))])),
  ];
}

/* Settings */

let saved = null, settingsError = "";

const loadSettings = () => get("/v1/settings").then(s => { saved = s; }, e => { settingsError = e.message; }).then(draw);

// failed is a page that could not load.
const failed = title => [hero(title, sentence(settingsError), button("Try again", "quiet", "try again", () => { settingsError = ""; draw(); }))];

async function save(changes) {
  const next = { ...saved, ...changes };
  settingsError = "";
  try {
    // Only what changed, because another device may have changed the rest.
    await post("/v1/settings", changes);
    // The page is drawn in one language and theme, so a change needs a new one.
    if (next.language !== saved.language || next.theme !== saved.theme) {
      if (window.orreryReload) window.orreryReload(); else location.reload();
      return;
    }
    saved = next;
  } catch (e) {
    settingsError = e.message;
  }
  draw();
}

function choice(id, label, value, values, onChange) {
  const s = el("select", "pick", ...values.map(([v, text]) => {
    const o = el("option", "", t(text));
    o.value = v;
    o.selected = v === value;
    return o;
  }));
  s.dataset.id = id;
  s.setAttribute("aria-label", t(label));
  s.addEventListener("change", () => onChange(s.value));
  return row(t(label), "", s);
}

const remoteTexts = {
  off: say("Off. This page only opens on this PC."),
  ready: say("On. You can open this page from anywhere. The connection is encrypted by Tailscale, and only your account can use it."),
  starting: say("Almost there. The first time can take a few minutes."),
  error: say("There's a problem. Orrery will keep trying."),
};

function settings() {
  if (offline) return home();
  if (!saved) {
    if (settingsError) return failed(t("Settings"));
    setTimeout(loadSettings);
    return [hero(t("Settings"), "")];
  }
  const remote = (status && status.remote) || { state: "starting" }, away = remote.state !== "off";
  const setAway = async on => {
    settingsError = await allowPhones(on);
    draw();
    if (on && !settingsError) showPageSteps();
  };
  return [
    hero(t("Settings"), ""),
    settingsError ? el("p", "fail", sentence(settingsError)) : null,
    el("div", "card",
      choice("language", say("Language"), saved.language, [["auto", say("Same as the system")], ...setup.languages.map(l => [l.code, l.name])], language => save({ language })),
      choice("theme", say("Appearance"), saved.theme, [["auto", say("Same as the system")], ["light", say("Light")], ["dark", say("Dark")]], theme => save({ theme })),
      switchRow("autostart", say("Start Orrery when you sign in to Windows"), "", saved.autostart, autostart => save({ autostart })),
      switchRow("awake", say("Keep this PC awake"), t("So that devices can always connect. Its screens still turn off, and on battery it sleeps as usual."),
        !!saved.keepAwake, async keepAwake => { await save({ keepAwake }); loadStatusPage(); })),
    el("h2", "", t("On your phone")),
    el("div", "card",
      // Only this PC may open itself to the outside.
      switchRow("away", say("Open this page on your phone"), t(remoteTexts[remote.state] || say("One more thing to set up.")), away, onHost ? setAway : null),
      away ? row(t("Add it to your phone"), t("Lock this PC, approve requests and see your devices from the phone."), button("Show me how", "quiet", "page steps", showPageSteps)) : null,
      away ? controlSetting() : null,
      away ? updateSetting() : null,
      (devices || []).length ? row(t("Streaming away from home"), t("This is set up for each device. Open the device and look under “Where it works”.")) : null),
    el("h2", "", t("About")),
    el("div", "card",
      row(t("Versions and updates"), "Orrery " + (saved.version || "?") + updatesReady(), button("Open", "quiet", "software", () => go({ page: "software" }))),
      row(t("Report a problem"), t("On GitHub, where everyone can read it."), button("Open", "quiet", "report", openReport))),
    starLine(),
  ];
}

// openReport gives the owner what others need to find a problem, ready to paste.
function openReport() {
  let text = "", error = "";
  openSheet(t("Report a problem"), () => [error ? el("p", "fail", sentence(error)) : !text ? el("p", "", t("Checking…")) : steps([
    [t("Copy this. It says what this PC runs and what Orrery checked, without names or addresses."), [copyBox(text)]],
    [t("Open the form on GitHub, say what happened and paste it there. Everyone can read it."), [outside("report", "Open the form")]],
  ])]);
  get("/v1/report").then(r => { text = r.text; }, e => { error = e.message; }).then(drawSheet);
}

/* The phone as this PC's touchpad and keyboard */

// The connection that carries them, and how it stands: "connecting", "on",
// "blocked" by Windows, "off" at the PC, "locked" or used "elsewhere".
let controlSocket = null, controlState = "connecting";

const controlNotes = {
  connecting: say("Connecting…"),
  on: say("One finger moves the mouse and a tap clicks. Two fingers scroll, and a tap with two is a right click."),
  blocked: say("Windows did not let this through. A permission prompt, the lock screen or a window with administrator rights needs someone at the PC."),
  off: say("This was turned off at the PC. To use it again, turn it on in Orrery's settings there."),
  locked: say("No device can connect to this PC until you unlock it."),
  elsewhere: say("Another of your devices is in control right now."),
};

// controlSend reports whether there was a connection to send event on.
function controlSend(event) {
  if (!controlSocket || controlSocket.readyState !== WebSocket.OPEN) return false;
  controlSocket.send(JSON.stringify(event));
  return true;
}

const controlClick = which => { controlSend({ button: which, down: true }); controlSend({ button: which }); };

function setControlState(state) {
  controlState = state;
  const note = document.getElementById("pad-note");
  if (!note) return;
  note.textContent = t(controlNotes[state]);
  note.className = state === "blocked" ? "warn" : "sub";
  document.getElementById("pad-again").hidden = state !== "elsewhere";
}

// keepControl connects while the page is open and in view, and only then, so
// that a phone in a pocket controls nothing.
function keepControl() {
  const want = place.page === "control" && !document.hidden;
  if (!want && controlSocket) controlSocket.close();
  if (!want || controlSocket || controlState === "elsewhere") return;
  setControlState(status && status.locked ? "locked" : status && !status.control ? "off" : "connecting");
  if (controlState !== "connecting") return;
  const socket = controlSocket = new WebSocket(location.origin.replace(/^http/, "ws") + "/v1/control");
  const alive = setInterval(() => controlSend({}), 5000);
  socket.onopen = () => setControlState("on");
  socket.onmessage = ev => setControlState(JSON.parse(ev.data).blocked ? "blocked" : "on");
  socket.onclose = async ev => {
    clearInterval(alive);
    controlSocket = null;
    if (ev.code === 4001) return setControlState("elsewhere");
    setControlState("connecting");
    // The service says whether it was turned off; otherwise try again.
    await Promise.all([load(), pause(1000)]);
    keepControl();
  };
}

document.addEventListener("visibilitychange", keepControl);

// pointerPace is how fast the mouse goes, which depends on the phone and on
// taste.
let pointerPace = 1;
try { pointerPace = Number(localStorage.getItem("pace")) || 1; } catch { /* no storage */ }

// touchpad turns fingers on e into mouse movements.
function touchpad(e) {
  const fingers = new Map();
  let most = 0, travelled = 0, used = false, hold = 0, last = 0;
  let move = [0, 0], scroll = [0, 0], frame = 0;
  // A slow connection gets fewer, longer movements instead of a queue.
  const flush = () => {
    frame = 0;
    if (controlSocket && controlSocket.bufferedAmount > 1000) return later();
    if (move[0] || move[1]) controlSend({ move });
    if (scroll[0] || scroll[1]) controlSend({ scroll });
    move = [0, 0];
    scroll = [0, 0];
  };
  const later = () => { frame = frame || requestAnimationFrame(flush); };
  e.addEventListener("pointerdown", ev => {
    ev.preventDefault();
    e.setPointerCapture(ev.pointerId);
    if (!fingers.size) {
      most = travelled = 0;
      used = false;
      hold = setTimeout(() => {
        used = true;
        // While a button is held, the finger is about to drag.
        if (most !== 1 || travelled > 8 || document.querySelector(".clicks [data-down]")) return;
        controlClick("right");
        if (navigator.vibrate) navigator.vibrate(15);
      }, 600);
    }
    fingers.set(ev.pointerId, [ev.clientX, ev.clientY]);
    most = Math.max(most, fingers.size);
    last = ev.timeStamp;
  });
  e.addEventListener("pointermove", ev => {
    const from = fingers.get(ev.pointerId);
    if (!from) return;
    const x = ev.clientX - from[0], y = ev.clientY - from[1], far = Math.hypot(x, y);
    fingers.set(ev.pointerId, [ev.clientX, ev.clientY]);
    travelled += far;
    // A finger that only taps still moves a little.
    if (travelled > 8 && most === 1) {
      const speed = far / Math.max(1, ev.timeStamp - last), gain = pointerPace * (1 + 1.5 * Math.min(2, speed));
      move = [move[0] + x * gain, move[1] + y * gain];
      later();
    } else if (travelled > 8 && most === 2) {
      // The page follows the fingers.
      scroll = [scroll[0] - x * 1.5, scroll[1] + y * 1.5];
      later();
    }
    last = ev.timeStamp;
  });
  const up = tapped => ev => {
    if (!fingers.delete(ev.pointerId) || fingers.size) return;
    clearTimeout(hold);
    if (tapped && !used && travelled <= 8 && most <= 2) controlClick(most === 1 ? "left" : "right");
  };
  e.addEventListener("pointerup", up(true));
  e.addEventListener("pointercancel", up(false));
  e.addEventListener("contextmenu", ev => ev.preventDefault());
  return e;
}

// held makes a button that does something when it is pressed and when it is let
// go. It leaves the phone's keyboard open.
function held(b, down, up) {
  const end = ev => { if (b.dataset.down) { delete b.dataset.down; up(ev); } };
  b.addEventListener("pointerdown", ev => { b.setPointerCapture(ev.pointerId); b.dataset.down = "1"; down(); });
  for (const type of ["pointerup", "pointercancel"]) b.addEventListener(type, end);
  for (const type of ["mousedown", "contextmenu"]) b.addEventListener(type, ev => ev.preventDefault());
  return b;
}

const mouseButton = (which, text) => held(button(text, "quiet", "mouse " + which, ev => { if (!ev.detail) controlClick(which); }),
  () => controlSend({ button: which, down: true }), () => controlSend({ button: which }));

// keyButton repeats its key while it is held, like a keyboard.
function keyButton([key, text, name]) {
  let timer = 0;
  // A key on a page that is gone or out of sight is no longer held.
  const again = wait => { timer = setTimeout(() => { if (b.isConnected && !document.hidden) { controlSend({ key }); again(60); } }, wait); };
  const b = held(press("key", "key " + key, ev => { if (!ev.detail) controlSend({ key }); }, t(text)),
    () => { controlSend({ key }); if (repeating.includes(key)) again(400); }, () => clearTimeout(timer));
  if (name) b.setAttribute("aria-label", t(name));
  return b;
}

const repeating = ["backspace", "left", "up", "down", "right", "quieter", "louder"];
const controlKeys = [
  ["escape", "Esc"], ["tab", "Tab"], ["windows", "Win"], ["backspace", "⌫", say("Backspace")], ["enter", "⏎", say("Enter")],
  ["left", "←", say("Left arrow")], ["up", "↑", say("Up arrow")], ["down", "↓", say("Down arrow")], ["right", "→", say("Right arrow")],
];
const moreKeys = [
  ["copy", say("Copy")], ["paste", say("Paste")], ["undo", say("Undo")], ["all", say("Select all")],
  ["tasks", say("All windows")], ["desktop", say("Show desktop")],
  ["play", say("Play or pause")], ["quieter", say("Quieter")], ["louder", say("Louder")], ["mute", say("Mute")],
];

function controlPage() {
  const note = el("p", "sub"), again = button("Use this one", "", "pad again", () => { controlState = ""; keepControl(); });
  note.id = "pad-note";
  note.setAttribute("role", "status");
  again.id = "pad-again";
  again.hidden = true;
  const pad = touchpad(el("div", "pad", note));
  const input = el("input"), send = el("button", "btn", t("Send"));
  input.type = "text";
  input.dataset.id = "type";
  input.maxLength = 2000;
  input.autocomplete = "off";
  input.autocapitalize = "none";
  input.enterKeyHint = "send";
  input.placeholder = t("Type or dictate here");
  input.setAttribute("aria-label", input.placeholder);
  send.addEventListener("mousedown", ev => ev.preventDefault());
  const form = formOf("typing", () => {
    // Enter in the empty box is Enter on the PC.
    if (controlSend(input.value ? { text: input.value } : { key: "enter" })) input.value = "";
  }, input, send);
  const more = el("details", "", el("summary", "", t("More keys")), el("div", "keys more", ...moreKeys.map(keyButton)));
  setTimeout(() => { setControlState(controlState); keepControl(); fitControl(); });
  return [
    el("div", "pad-head", press("back", "back", () => go({ page: "home" }), "‹ " + t("Devices")), el("h1", "name", hostName()),
      button("Help", "quiet", "pad help", () => openSheet(t("Use the phone as a touchpad and keyboard"), controlHelp))),
    el("div", "pad-box", pad, again),
    el("div", "clicks", mouseButton("left", say("Left click")), mouseButton("right", say("Right click"))),
    form,
    el("div", "keys", ...controlKeys.map(keyButton)),
    more,
  ];
}

function controlHelp() {
  const pace = el("input");
  pace.type = "range";
  [pace.min, pace.max, pace.step, pace.value] = [0.4, 2.6, 0.2, pointerPace];
  pace.addEventListener("input", () => {
    pointerPace = Number(pace.value);
    try { localStorage.setItem("pace", pace.value); } catch { /* it lasts until the page closes */ }
  });
  return [
    el("p", "", t(controlNotes.on)),
    el("p", "", t("To drag, hold Left click and move another finger on the pad. A long press is a right click too.")),
    el("p", "", t("What you type goes to the PC when you tap Send. The phone's own keyboard can also take dictation.")),
    el("p", "", t("Windows keeps permission prompts and the lock screen to whoever is at the PC.")),
    el("label", "field", t("Pointer speed"), pace),
  ];
}

// fitControl keeps the page within what the phone's keyboard leaves free.
function fitControl() {
  const v = window.visualViewport, main = document.getElementById("main"), on = v && place.page === "control";
  main.style.height = on ? Math.round(v.height) + "px" : "";
  main.classList.toggle("tight", !!on && v.height < 480);
  if (on) scrollTo(0, 0);
}
if (window.visualViewport) visualViewport.addEventListener("resize", fitControl);

// controlRow leads a phone to its touchpad, once the PC allows that.
const controlRow = () => onHost || !status.control || status.locked || !matchMedia("(any-pointer: coarse)").matches ? null
  : el("div", "card gapped", row(t("Touchpad and keyboard"), t("Control this PC from here. Handy when its picture is on a TV."), button("Open", "", "control", () => go({ page: "control" }))));

// controlSetting lets phones do that. Only this PC can, so a phone only sees
// how it stands.
function controlSetting() {
  if (!status || status.control === undefined) return null;
  const set = async on => {
    settingsError = await post("/v1/control", { on }).then(() => "", e => e.message);
    await load();
    draw();
  };
  return switchRow("control", say("Use the phone as a touchpad and keyboard"), t(onHost ? say("Open this page on the phone to use it. This PC shows when a phone controls it, with a button to stop that.")
    : status.control ? say("On. It is on the Devices page.") : say("Off. Only Orrery on the PC can turn it on.")), status.control,
  onHost ? on => !on ? set(false)
    : ask(t("Let your phone control this PC?"), t("Any device that can open this page can then move the mouse and type here, as if it sat in front of this PC. Windows still keeps permission prompts and the lock screen to whoever is at the PC."), say("Allow"), () => set(true)) : null);
}

// updateSetting lets phones update Orrery. Windows has to allow it, which only
// someone at this PC can confirm.
function updateSetting() {
  const u = status && status.update;
  if (!u || u.phone === undefined) return null;
  const set = async on => {
    settingsError = await post("/v1/update/phone", { on }).then(() => "", e => e.message);
    do {
      await load();
      draw();
      await pause(700);
    } while (status.update.working === "asking" && !offline);
    await load();
    settingsError = settingsError || status.update.error || "";
    draw();
  };
  return switchRow("phone update", say("Updates and repairs from your phone"), t(u.working === "asking" ? updateWork.asking
    : !onHost ? (u.phone ? say("On. Updates appear on the Devices page, and the Status page can restart streaming.") : say("Off. Only Orrery on the PC can turn it on."))
      : u.phone ? say("The phone can update Orrery and the streaming engine, and restart streaming. Nobody has to be at the PC.")
        : say("So that you don't have to be at the PC for it. Windows asks for permission when you turn this on.")), u.phone, onHost ? set : null, u.working);
}

// tailscaleStep is the first step of everything that works away from home.
function tailscaleStep() {
  const tn = status.tailnet || {};
  if (tn.backendState === "Running") return [t("Tailscale is connected on this PC."), [], true];
  if (!onHost) return [t("Open Orrery on this PC and sign in there."), []];
  return [t(!tn.installed || tn.backendState === "Stopped" ? "Turn Tailscale on on this PC." : "Sign in to Tailscale on this PC. A free account is enough."), [tailscaleControl()]];
}

// tailscaleSetup is what this page is doing about Tailscale: "turning on",
// "signing in" or nothing, and what went wrong.
let tailscaleSetup = { doing: "", error: "" };

// tailscaleControl turns Tailscale on and signs in to it.
function tailscaleControl() {
  const tn = status.tailnet || {}, { doing, error } = tailscaleSetup;
  const run = (now, act) => async () => {
    tailscaleSetup = { doing: now, error: "" };
    draw();
    try {
      await act();
      tailscaleSetup.error = "";
    } catch (e) {
      tailscaleSetup = { doing: "", error: e.message };
    }
    await load();
    draw();
  };
  const signIn = async () => {
    tailscaleSetup.doing = "signing in";
    if (!(await post("/v1/tailscale/connect")).signIn) tailscaleSetup.doing = "";
  };
  const start = run("turning on", async () => {
    await post("/v1/tailscale/install");
    let now;
    do {
      await pause(1500);
      now = (await get("/v1/software")).tailscale;
    } while (now.working);
    if (now.error) throw new Error(now.error);
    await signIn();
  });
  const connect = run("signing in", signIn);
  const b = button(!tn.installed || tn.backendState === "Stopped" ? "Turn it on" : "Sign in", "", "tailscale", tn.installed ? connect : start);
  // The browser may have been closed, so signing in can start again.
  b.disabled = doing === "turning on";
  const note = doing === "turning on" ? t("This takes a moment. If Windows asks for permission, choose Yes.")
    : doing === "signing in" && tn.installed ? t("Finish signing in in your browser. This page will then continue on its own.") : "";
  return el("div", "stack", el("div", "", b), note ? el("p", "sub", note) : null,
    error ? el("p", "fail", sentence(error)) : null, error && !tn.installed ? link("tailscale") : null);
}

// tailnetAddress is where devices on other networks find this PC, if they can.
function tailnetAddress() {
  const tn = status.tailnet || {};
  return tn.backendState === "Running" ? (tn.ips || []).find(a => a.includes(".")) : undefined;
}

// forMoonlight adds the engine's port to an address if it is not the usual one.
const forMoonlight = address => address && status.port ? address + ":" + status.port : address;

const leaveHome = say("Turn AmneziaWG on when you leave home.");

// oneVPN says why a phone that worked before no longer gets through.
const oneVPN = app => el("p", "sub", fill("A phone or TV runs only one VPN at a time. Turning on another VPN or a proxy app disconnects {app}, so turn {app} on again before you stream.", { app }));

// awayPages are the pages that make a device able to stream from other networks.
// d is the device if it was added before, which is when it can get a key. One that
// had a key does not have to answer again.
function awayPages(type, d, had) {
  const ask = type === "phone" && !had ? questions(true) : [];
  if (d && !foreign && (had || type === "phone" && lineFits())) return [...ask, "amneziawg", "code", "enter", "attempt"];
  return [...ask, ...herePage(type, awayAt), "tailscale", "address", "done"];
}

// awayAt is the page that the dialog shows.
let awayAt = "";

const awayButton = (cls, type, d) => button("Show me how", cls, "away steps", () => {
  const had = !!(d && d.line), now = () => d && (devices || []).find(x => x.id === d.id), pages = () => awayPages(type, now(), had);
  // Whoever was just adding the phone has answered already. Only an iPhone from
  // mainland China has a key.
  if (place.page !== "add") phone = appStore = "";
  if (had) [phone, appStore] = ["iphone", "mainland"];
  foreign = false;
  awayAt = "";
  awayAt = had ? "code" : firstOpen(pages());
  const move = by => {
    const names = pages(), n = names.indexOf(awayAt) + by;
    if (n >= names.length) return closeSheet();
    awayAt = names[n];
    turn();
  };
  const turn = () => {
    arrive("#sheet");
    document.getElementById("sheet-body").scrollTop = 0;
  };
  // The phone's key is of no use then, and nobody should get in with it.
  const useTailscale = async () => {
    const key = (now() || {}).line;
    foreign = true;
    awayAt = firstOpen(pages());
    turn();
    if (key) await change(d, "line/remove");
  };
  openSheet(t("Use it away from home"), () => {
    const names = pages();
    if (!names.includes(awayAt)) awayAt = names[0]; // the device was removed meanwhile
    const at = names.indexOf(awayAt), [title, lead, body, next, ready = true] = guide[awayAt](type, now(), () => move(1), useTailscale);
    return wizard(at + 1, title, lead, [el("div", "stack gap", ...body)], [at > 0 ? button("Back", "quiet", "guide back", () => move(-1)) : el("span"),
      next ? unless(!ready, button(next, "", "guide next", () => move(1))) : null], names.length);
  });
});

// line is what this page is doing about a phone's code: whether it is being made,
// what went wrong, or the code itself.
let line = {};

// makeCode gives a phone a new key, which this page shows until it is closed.
async function makeCode(d) {
  const mine = line = { doing: true };
  draw();
  try {
    await post("/v1/line/allow");
    do {
      await pause(700);
      await load();
    } while (status.line.working && !offline);
    if (status.line.error) throw new Error(status.line.error);
    mine.code = await post("/v1/devices/" + encodeURIComponent(d.id) + "/line");
  } catch (e) {
    mine.error = e.message;
  }
  mine.doing = false;
  await load();
  draw();
}

// codePage gives a phone its key.
function codePage(type, d, next, useTailscale) {
  const { doing, error, code } = line, seen = d.line && d.line.seen && !doing;
  const title = t("Make a code for this phone");
  if (!onHost) return [title, t("Open Orrery on the PC and choose this device there."), [], say("Continue"), false];
  const make = el("div", "", unless(doing, button(d.line || code ? "Make a new code" : "Make a code", code || error === noWay ? "quiet" : "", "make code", () => makeCode(d))));
  // The code has done its work once the phone got through, and nobody else needs
  // to see it.
  if (code && seen) return [title, t("The phone got through. It now works away from home, too."), [], say("Continue")];
  if (code) return [title, t("In AmneziaWG, choose +, then “Create from QR code”, and scan this. Give it any name and allow the VPN."), [
    drawCode(code.qr, "qr big", t("QR code: ") + "AmneziaWG"),
    el("p", "sub", t("Whoever has this code gets in like this phone, so do not photograph or send it. It is shown only once.")), make], say("Continue")];
  return [title, d.line && !doing && !error ? t("This phone already has a key. A new code replaces it.") : "", [make,
    doing ? el("p", "sub", t("This can take half a minute. If Windows asks for permission, choose Yes."))
      : error ? el("div", "stack", ...(error === noWay ? [el("p", "", t(noAddress)), button("Show me how", "", "help", () => openHelp(d, "home", useTailscale))]
        : [el("p", "fail", sentence(error))]), button("Use Tailscale instead", "quiet", "use tailscale", useTailscale)) : null], say("Continue"), false];
}

const lineLimits = () => el("p", "sub", t("It works while somebody is signed in to Windows on this PC. If your home gets a new internet address, the phone needs a new code, and Orrery tells you."));

// lineRow takes a phone's key back.
const lineRow = d => !d.line ? null : row("AmneziaWG" + (d.line.seen ? " · " + fill("last connected {time}", { time: when(d.line.seen) }) : ""),
  t("This phone has a key of its own."),
  button("Take the key back", "danger", "line remove", () => ask(t("Take the key back?"), t("This phone then no longer gets in from outside. At home it still works."), say("Take the key back"),
    () => change(d, "line/remove"))));

const watching = text => el("div", "watching", el("i", "spin"), el("span", "sub", t(text)));

// overLine is whether this page came to a phone over AmneziaWG.
const overLine = () => !!status && !!status.overLine;

// openPhonePage lets a phone open this page: the owner allows it, opens the
// address on the phone and compares the number that both show.
function openPhonePage(d) {
  let link = null, confirmed = false;
  const now = () => ((devices || []).find(x => x.id === d.id) || {}).line || {};
  const path = "/v1/devices/" + encodeURIComponent(d.id) + "/page";
  const allow = async () => {
    const worked = await tried(post(path, { on: true }).then(res => { link = res; }));
    await load();
    draw();
    return worked;
  };
  const confirm = async number => {
    confirmed = await tried(post(path + "/confirm", { number }).then(() => true));
    await load();
    draw();
  };
  const show = () => openSheet(t("Manage Orrery from this phone"), () => {
    if (confirmed) {
      return wizard(4, t("That’s it"), t("The phone now opens Orrery while AmneziaWG is on."), [
        el("p", "", t("To open it like an app, tap Share in Safari, then Add to Home Screen. If it shows a number again, confirm it here once more.")),
      ], [el("span"), button("Done", "", "line page done", closeSheet)], 4);
    }
    const number = now().number;
    if (number) {
      return wizard(3, t("Does the phone show this number?"), "", [el("p", "exact big", number)], [
        button("No", "quiet", "line page no", () => tell(t("Do not let it in"), t("Open the address on the phone again and compare the new number. If it differs again, somebody else has the phone’s key: choose “Take the key back”."))),
        button("Yes, let it in", "", "line page yes", () => confirm(number))], 4);
    }
    if (now().page && link) {
      return wizard(2, t("Open this address on the phone"), t("Turn on AmneziaWG on the phone. Then scan this with the camera."), [el("div", "stack gap",
        el("div", "scan", drawCode(link.qr, "qr", t("QR code: ") + link.url), el("p", "exact", link.url)),
        el("p", "sub", t("The browser says “Not Secure” because this address has no certificate. AmneziaWG encrypts the connection. Open the address only while AmneziaWG is on.")),
        watching(say("Waiting for the phone.")))], null, 4);
    }
    return wizard(1, t("Open Orrery on this phone?"), t("The phone can then add and remove devices, change what they may do and lock this PC, also away from home."), [
      el("p", "sub", t("So can anyone who holds the unlocked phone. You can turn this off here at any time."))],
    [button("Cancel", "quiet", "line page cancel", closeSheet), button("Turn on", "", "line page on", allow)], 4);
  });
  if (now().page && !now().number) allow().then(worked => { if (worked) show(); });
  else show();
}

const streamFails = say("If Moonlight says “RTSP handshake failed”, delete this PC in Moonlight and add it again with the address Orrery gives the phone.");

// updating is the version that a phone updates Orrery from, until that ends.
let updating = "";

// followUpdate waits until Orrery has closed and opened again. The new version
// brings its own page.
async function followUpdate() {
  if (!saved) saved = await get("/v1/settings").catch(() => null);
  updating = (saved || {}).version || "?";
  const end = Date.now() + 6 * 60000;
  await load();
  while (Date.now() < end) {
    await pause(2000);
    await load();
    // The phone may only have lost its connection, so this does not say that
    // Orrery has closed.
    if (offline) continue;
    const now = await get("/v1/settings").catch(() => null);
    if (now && now.version !== updating) {
      sessionStorage.setItem("orrery-updated", now.version);
      location.reload();
      return;
    }
    if (now && !status.update.working) break;
  }
  const failure = status.update && status.update.error;
  updating = "";
  draw();
  tell(t("That did not work"), sentence(failure || say("this did not finish. Try again, or do it at the PC")));
}

const updateWork = {
  asking: say("Starting. If Windows asks for permission, choose Yes."),
  checking: say("Checking…"),
  downloading: say("Downloading…"),
  installing: say("If Windows asks for permission, choose Yes. Orrery then closes and opens again."),
};

// updateRow offers the newest version. With look, it can also look for a newer
// one, because the last check may be a day old.
function updateRow(look) {
  const u = status.update, working = !!u.working;
  const act = path => async () => {
    if (path === "check") {
      u.working = "checking";
      draw();
    }
    try {
      await post("/v1/update/" + path);
      if (path === "install" && !onHost) return followUpdate();
    } catch {
      // The row says what went wrong.
    }
    await load();
    while (status.update && status.update.working && !offline) {
      await pause(1000);
      await load();
    }
    if (path === "check") loadSoftware();
  };
  const here = onHost || u.phone;
  const text = working ? t(!onHost && u.working === "installing" ? "Orrery downloads the update, closes and opens again." : updateWork[u.working])
    : u.error ? problem(u.error)
      : u.version ? t(!here ? "Update it at the PC. To do it from here the next time, turn that on in Orrery's settings on the PC."
        : status.streaming ? "A device is streaming. Update when it is done." : "It takes about a minute. Your devices and settings stay.")
        : versionText(saved && saved.version) + " · " + (u.checked ? fill("This is the newest version. Checked {time}.", { time: when(u.checked) }) : t("Not checked yet."));
  const buttons = [
    u.version ? outside("releases", "What's new") : null,
    look ? unless(working, button("Check now", "quiet", "check for updates", act("check"))) : null,
    u.version && here ? unless(working || status.streaming, button("Update", "", "update", act("install"))) : null,
  ];
  return wide(row(u.version ? fill("{name} {version} is ready", { name: "Orrery", version: u.version }) : "Orrery", text, ...buttons));
}

/* Versions and updates */

// software are the engine and Tailscale, as the service last described them.
let software = null;

const loadSoftware = () => get("/v1/software").then(s => { software = s; }, e => { settingsError = e.message; }).then(draw);

const versionText = version => fill("Version {version}", { version: version || "?" });

// updatesReady names what can be updated, for the settings page.
function updatesReady() {
  const u = status && status.update, tn = (status && status.tailnet) || {};
  const ready = [u && u.version ? ["Orrery", u.version] : null, tn.latest ? ["Tailscale", tn.latest] : null].filter(Boolean);
  return ready.map(([name, version]) => " · " + fill("{name} {version} is ready", { name, version })).join("");
}

function softwarePage() {
  const back = press("back", "back", () => go({ page: "settings" }), "‹ " + t("Settings"));
  if (offline || !status) return [back, ...home()];
  if (!saved || !software) {
    if (settingsError) return [back, ...failed(t("Versions and updates"))];
    if (!saved) setTimeout(loadSettings);
    if (!software) setTimeout(loadSoftware);
    return [back, hero(t("Versions and updates"), t("Checking…"))];
  }
  return [back, hero(t("Versions and updates"), t("Orrery never installs anything without asking, or while a device is streaming.")),
    el("div", "card",
      status.update ? updateRow(true) : row("Orrery", versionText(saved.version), outside("releases", "Get the newest version")),
      softwareRow("engine", t("Streaming engine") + (software.engine && software.engine.name ? " · " + software.engine.name : "")),
      softwareRow("tailscale", "Tailscale")),
    el("div", "space"),
    (software.engine || {}).choice ? el("div", "card", switchRow("early engine", say("Get new versions of the engine early"),
      t("Orrery offers them as soon as they pass its automatic tests. Otherwise it waits until they have been out for a week."), !!saved.earlyEngine, async earlyEngine => { await save({ earlyEngine }); loadSoftware(); })) : null,
    el("div", "space"),
    status.update ? el("div", "card", switchRow("update check", say("Look for updates every day"),
      t("Orrery asks GitHub for its newest version. This sends nothing about your PC."), !saved.noUpdateCheck, on => save({ noUpdateCheck: !on }))) : null,
  ];
}

// softwareRow shows a program Orrery works with, and offers its update.
function softwareRow(id, name) {
  const p = software[id] || {}, busy = Object.values(software).some(x => x.working) || !!restarting().working;
  const here = onHost || id === "engine" && mayRepair();
  const about = () => {
    if (!p.version) return t(id === "engine" ? "Not found on this PC. Run OrrerySetup again." : "Off. You only need it away from home.");
    const now = versionText(p.version) + (p.next ? " → " + p.next : "") + " · ";
    if (p.next) {
      return now + t(!here ? say("Update it at the PC, because Windows asks for permission there.")
        : status.streaming ? say("A device is streaming. Update when it is done.")
          : id === "engine" ? say("Streaming stops for a few minutes. Your devices and settings stay.") : say("Devices away from home lose the connection for a moment."));
    }
    if (id === "engine") {
      return now + (!p.tested ? t("You update this engine yourself.")
        : p.tested === p.version ? t("Orrery is tested with this version.") : fill("It is newer than {version}, which Orrery is tested with.", { version: p.tested }));
    }
    if ((status.tailnet || {}).builtIn) return now + t("It comes with Orrery and is updated with it.");
    return (status.tailnet || {}).backendState === "Running" ? now + t("This is the newest version.") : versionText(p.version);
  };
  const text = p.working ? t(onHost ? "Updating. This can take a few minutes. If Windows asks for permission, choose Yes." : "Updating. This can take a few minutes.")
    : p.restart ? t("Restart this PC to finish the update.")
      : p.error ? problem(p.error) : about();
  const update = p.next && here ? unless(busy || status.streaming, button("Update", "", "update " + id, async () => {
    await tried(post("/v1/software/" + id + "/update"));
    do {
      await loadSoftware();
      await pause(1500);
    } while (Object.values(software).some(x => x.working) && !offline);
    await loadSoftware();
    load();
  })) : null;
  return wide(row(name, text, update));
}

// starLine asks once, at the very end of the settings.
function starLine() {
  const star = el("span", "star-mark", drawing(24, "", ["M12 2.8l2.8 6 6.6.8-4.9 4.5 1.3 6.5L12 17.4l-5.8 3.2 1.3-6.5L2.6 9.6l6.6-.8z"], {}));
  const open = outside("repository", say("A star on GitHub"));
  return el("div", "star", star, el("p", "sub", t("If Orrery helps you, a star on GitHub helps others find it.")), open);
}

// outside is a button that opens one of the links in the browser.
const outside = (key, text, cls = "quiet") => button(text || "Open", cls, "open " + key, () => { if (window.orreryOpen) window.orreryOpen(key); else window.open(links[key], "_blank", "noopener"); });

const mobileDataText = () => t(onHost ? say("The streaming engine has to allow it once. Windows asks for permission, and streaming restarts.")
  : say("Open Status in Orrery on the PC and allow it there."));

// mobileDataStep comes before the address, which changes with it.
const mobileDataStep = type => type !== "phone" || !status.mobileData ? []
  : [[t("A phone on mobile data may not be able to stream from this PC."), [el("p", "sub", mobileDataText()), onHost ? mobileDataControl() : null]]];

// mobileDataControl lets phones on mobile data reach the engine. Only someone at
// this PC can allow that.
function mobileDataControl() {
  const { working, error } = status.mobileData || {};
  const allow = () => engineWork("/v1/engine/mobile-data", () => status.mobileData || {});
  return el("div", "stack", el("div", "", unless(working, button("Allow", "", "allow mobile data", allow))), working ? el("p", "sub", t("Starting. If Windows asks for permission, choose Yes.")) : null,
    error && !working ? el("p", "fail", sentence(error)) : null);
}

// addressSteps bring this PC's address into Moonlight on a device. The one for
// a phone is too long to type, so it is copied on the phone itself.
function addressSteps(type) {
  const long = type === "phone" ? status.phoneAddress : "", address = long || forMoonlight(tailnetAddress());
  const paste = [t("Open Moonlight on the phone, choose + (Add PC) and paste it."), []];
  const code = long && onHost ? qrCode("address") : null;
  if (code) {
    return [[t("Scan this with the phone’s camera. The address opens on the phone, ready to copy."),
      [el("div", "scan", code, el("p", "sub", t("The phone needs Tailscale turned on for this.")))]], paste];
  }
  if (long && !onHost) return [[t("Copy this PC’s address:"), [copyBox(long)]], paste];
  return [[t(long ? "Open Moonlight on the phone, choose + (Add PC) and enter this address, with its brackets:"
    : "Open Moonlight on the device, choose + (Add PC) and enter this address:"),
    [address ? el("p", "exact big", address) : el("p", "sub", t("The address appears here once Tailscale is connected on this PC."))]]];
}

// addressPage is what a phone shows after scanning the code for the address.
const addressPage = () => [
  steps(addressSteps("phone")),
  el("p", "", t("If Moonlight then shows 4 digits, enter them in Orrery where you are adding the phone.")),
  el("p", "sub", t(streamFails)),
];

// allowPhones lets the owner's other devices open this page, or stops that. It
// returns what went wrong.
async function allowPhones(on) {
  const error = await post("/v1/usage", { usage: on ? "anywhere" : "home" }).then(() => "", e => e.message);
  await load();
  loadStatusPage(); // more has to be right for use away from home
  return error;
}

const showPageSteps = () => openSheet(t("Open this page on your phone"), pageSteps);

// pageSteps follows what is still missing to open this page on a phone.
function pageSteps() {
  const remote = status.remote || {}, tn = status.tailnet || {};
  const phones = (tn.devices || []).filter(d => /android|ios/i.test(d.os));
  const ip = tailnetAddress();
  const open = {
    ready: () => el("div", "scan", qrCode("panel"), onHost ? el("p", "exact", remote.url) : link("panel")),
    starting: () => el("p", "sub", t("Getting a certificate. The first time can take a few minutes.")),
    error: () => el("p", "fail", sentence(remote.error)),
  }[remote.state] || (() => el("p", "sub", t("The address appears here once the steps above are done.")));
  // Only this PC may open itself to the outside.
  const off = remote.state === "off";
  const allow = off ? [t("Allow your own devices to open this page. The connection is encrypted by Tailscale."), [
    button("Allow", "", "allow phones", async () => { const error = await allowPhones(true); if (error) tell(t("That did not work"), sentence(error)); })]]
    : [t("Your own devices may open this page."), [], true];
  return [
    (devices || []).some(d => d.line) ? el("p", "sub", t("This is for phones with Tailscale. For a phone with AmneziaWG, choose the phone on the Devices page.")) : null,
    steps([
      allow,
      tailscaleStep(),
      tn.https ? [t("Certificates are on."), [], true]
        : [t("Open your Tailscale DNS settings, scroll to HTTPS Certificates and choose Enable HTTPS. This PC's name then appears in public certificate logs."), [link("tailscale-dns")]],
      phones.length ? [t("Your phone is connected: ") + phones.map(d => d.name).join(", "), [], true]
        : [signInDevice(), [scan("tailscale", "phone")]],
      [t("Open this page on the phone. iPhone: in Safari, tap Share, then Add to Home Screen. Android: open the browser's menu, then Add to Home screen. From then on the Orrery icon opens it like an app."), [open()]],
    ]),
    remote.state === "ready" && ip ? el("details", "", el("summary", "", t("The phone cannot open the page?")), el("div", "stack",
      el("p", "sub", t("Turn Tailscale off and on in its app, then try again. If it still fails, open this address instead:")),
      el("p", "exact", "http://" + ip),
      oneVPN("Tailscale"),
      el("p", "sub", t("On an iPhone, turn on VPN On Demand in the Tailscale app's settings so it connects by itself.")))) : null,
  ];
}

const showAddress = location.hash === "#address";
if (!onHost) history.replaceState(place, "", location.pathname);
draw();
if (!onHost && navigator.serviceWorker) navigator.serviceWorker.register("/worker.js").catch(() => {});
const updated = onHost ? null : sessionStorage.getItem("orrery-updated");
if (updated) sessionStorage.removeItem("orrery-updated");
load().then(() => { if (updated && !sheet) tell(t("Orrery is up to date"), versionText(updated), t("Your devices and settings are as they were.")); if (showAddress && !offline) openSheet(t("This PC’s address for Moonlight"), addressPage); });
// A page that nobody sees asks for nothing, and catches up once it is seen.
const seen = () => onHost || !document.hidden;
setInterval(() => { if (seen()) load(); }, 5000);
setInterval(() => { if (seen() && place.page === "status" && !sheet) loadStatusPage(); }, 30000);
document.addEventListener("visibilitychange", () => {
  if (onHost || document.hidden) return;
  steady = false;
  missed = 0;
  load();
});
