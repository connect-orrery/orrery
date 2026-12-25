"use strict";

let language = setup.language, page = setup.update ? "working" : "usage", usage = setup.update ? "" : "home", failure = "", left = [];
// step is the last step the program reported.
let step = "";

const t = text => (setup.words[language] || {})[text] || text;
const fill = (text, values) => t(text).replace(/\{(\w+)\}/g, (all, k) => k in values ? values[k] : all);
// say marks a text that is translated later, where it is shown.
const say = text => text;

function el(tag, cls, ...children) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  e.append(...children.filter(c => c !== null && c !== undefined));
  return e;
}

function button(text, cls, onClick) {
  const b = el("button", ("btn " + cls).trim(), t(text));
  b.type = "button";
  b.addEventListener("click", onClick);
  return b;
}

function drawing(...paths) {
  const ns = "http://www.w3.org/2000/svg", s = document.createElementNS(ns, "svg");
  for (const [k, v] of Object.entries({ viewBox: "0 0 24 24", width: 24, height: 24, fill: "none", stroke: "currentColor", "stroke-width": 1.8, "stroke-linejoin": "round", "aria-hidden": "true" })) s.setAttribute(k, v);
  for (const d of paths) {
    const p = document.createElementNS(ns, "path");
    p.setAttribute("d", d);
    s.append(p);
  }
  return el("span", "pic", s);
}

// go shows another page. Its heading gets the focus, so that a screen reader
// says what is on it.
function go(next) {
  page = next;
  draw();
  const heading = document.querySelector("#main h1");
  heading.tabIndex = -1;
  heading.focus();
}

function usagePage() {
  const choice = (value, picture, name, text) => {
    const b = el("button", "choice", picture, el("span", "", el("span", "name", t(name)), el("span", "sub", t(text))));
    b.type = "button";
    b.setAttribute("role", "radio");
    b.setAttribute("aria-checked", String(usage === value));
    const choose = to => { usage = to; draw(); document.querySelector('[aria-checked="true"]').focus(); };
    b.addEventListener("click", () => choose(value));
    b.addEventListener("keydown", ev => { if (ev.key.startsWith("Arrow")) choose(value === "home" ? "anywhere" : "home"); });
    return b;
  };
  const choices = el("div", "",
    choice("home", drawing("M4 11l8-7 8 7v8a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1z", "M10 20v-6h4v6"), say("At home only"), say("Your devices only need Moonlight, a free app.")),
    choice("anywhere", drawing("M12 3a9 9 0 1 0 0 18a9 9 0 1 0 0-18z", "M3 12h18", "M12 3c5 5 5 13 0 18c-5-5-5-13 0-18z"), say("At home and away"), say("Also turns on Tailscale, which connects your own devices and is free.")));
  choices.setAttribute("role", "radiogroup");
  choices.setAttribute("aria-label", t("Where will you use it?"));
  return [el("h1", "", t("Where will you use it?")), el("p", "lead", t("You can change this later.")), choices,
    el("div", "foot", el("span", "sub", setup.engine ? "" : t("Installs Vibepollo, the open source streaming engine, and Orrery.")),
      button(setup.engine ? say("Continue") : say("Install"), "", () => setup.engine ? go("engine") : install()))];
}

function enginePage() {
  const old = { engine: setup.replace };
  return [el("h1", "", setup.replace ? fill("This PC already has {engine}", old) : t("This PC already has a streaming engine")),
    el("p", "lead", setup.replace ? fill("Orrery needs Vibepollo, which is built on {engine} and takes its place. Your settings and paired devices stay.", old) : t("Orrery works with it and keeps your paired devices.")),
    el("div", "note", el("span", "name", t("Its login will change")),
      el("p", "", t("Orrery replaces the login of the engine's own settings page with one that only Orrery knows. You will not need that page: devices, permissions and screens are set in Orrery."))),
    el("div", "foot", button("Back", "quiet", () => go("usage")), setup.replace ? button(fill("Replace {engine}", old), "", install) : button("Install", "", install))];
}

// parts are what the owner sees of the steps, in their order.
const parts = [
  ["tailscale.", say("Set up Tailscale")],
  ["engine.install engine.ready", say("Install the streaming engine")],
  ["engine.admin-page engine.tray engine.screens engine.menu engine.ipv6 tailnet.ports tv.search engine.hook engine.account", say("Secure the streaming engine")],
  ["engine.restart engine.token", say("Connect Orrery to the streaming engine")],
  ["desktop.", say("Add Orrery to the Start menu")],
];

// partOf returns the index of the part a step belongs to, or -1.
const partOf = id => parts.findIndex(([ids]) => ids.split(" ").some(x => x.endsWith(".") ? id.startsWith(x) : x === id));

function workingPage() {
  if (setup.update) {
    return [el("h1", "", t("Updating Orrery")), el("ol", "", el("li", "now", el("i", ""), el("span", "", t("This takes a moment."))))];
  }
  const now = partOf(step);
  return [el("h1", "", t("Setting up")), el("p", "lead", t("This can take a few minutes.")),
    el("ol", "", ...parts.map(([ids, name], i) => {
      if (ids === "tailscale." && usage !== "anywhere") return null;
      return el("li", i < now ? "done" : i === Math.max(now, 0) || (now < 1 && usage !== "anywhere" && i === 1) ? "now" : "", el("i", "", i < now ? "✓" : ""), el("span", "", t(name)));
    }))];
}

function failedPage() {
  // The name of the step comes first. What happens often has a translation, with
  // advice in it.
  const reason = failure.replace(/^.*?: /, ""), known = reason in Object.values(setup.words)[0], text = t(reason);
  return [el("h1", "", t("That did not work")), el("p", "lead", t("Nothing is lost. Try again, and Orrery picks up where it left off.")),
    el("div", "note", el("span", "name", t("What went wrong")), el("p", "", known ? text[0].toUpperCase() + text.slice(1) + (/[.。]$/.test(text) ? "" : ".") : language === "en" ? failure : t("The details, in English:") + " " + failure),
      known ? null : el("p", "", t("If it happens again, restart this PC and run OrrerySetup once more."))),
    el("div", "foot", button("Close", "quiet", () => window.orreryFinish("later")), button("Try again", "", install))];
}

function donePage() {
  if (setup.update) {
    return [el("h1", "", t("Orrery is up to date")), el("p", "lead", fill("Version {version}. Your devices and settings are as before.", { version: setup.version })),
      el("div", "foot", button("Close", "quiet", () => window.orreryFinish("later")), button("Open Orrery", "", () => window.orreryFinish("open")))];
  }
  return [el("h1", "", t("Orrery is ready")), el("p", "lead", t("Add your first device now. It takes about 3 minutes, and Orrery guides you through it.")),
    el("p", "lead", t("To open Orrery later, use the Start menu or its icon next to the clock.")),
    left.includes("tailscale.signin") ? el("div", "note", el("span", "name", t("For use away from home")), el("p", "", t("When you add a device that is somewhere else, Orrery helps you sign in to Tailscale."))) : null,
    left.includes("windows.restart") ? el("div", "note", el("span", "name", t("Restart this PC once")), el("p", "", t("The streaming engine needs it to finish its virtual display. You can add a device before or after."))) : null,
    el("div", "foot", button("Later", "quiet", () => window.orreryFinish("later")), button("Add a device", "", () => window.orreryFinish("add")))];
}

function draw() {
  document.documentElement.lang = language;
  document.getElementById("tagline").textContent = t("Use this PC on any screen");
  document.getElementById("main").replaceChildren(...{ usage: usagePage, engine: enginePage, working: workingPage, failed: failedPage, done: donePage }[page]().filter(Boolean));
}

function install() {
  step = "";
  go("working");
  window.orreryInstall(usage);
}

// The program calls these while it works.
window.orreryStep = id => {
  // A repeated restart does not take the list back.
  if (partOf(id) >= partOf(step)) step = id;
  if (page === "working") draw();
};
window.orreryDone = (error, manual) => {
  failure = error;
  left = manual || [];
  go(error ? "failed" : "done");
};

const dark = matchMedia("(prefers-color-scheme: dark)");
const theme = () => { document.documentElement.dataset.theme = dark.matches ? "dark" : "light"; };
dark.addEventListener("change", theme);
theme();

const select = document.getElementById("language");
select.append(...setup.languages.map(l => new Option(l.name, l.code, false, l.code === language)));
select.addEventListener("change", () => {
  language = select.value;
  window.orreryLanguage(language);
  draw();
});
draw();
if (setup.update) install();
