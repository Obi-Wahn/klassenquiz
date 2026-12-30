"use strict";
// Reihenfolge, Zuordnen, Ton und das stückweise aufgedeckte Bild, für alle Seiten.

const zumOrdnen = (f) => f.typ === "reihenfolge" || f.typ === "zuordnen";
const geloest = (f) => Boolean(f.richtig || f.loesung || f.folge);

// ---------- Ton ----------

// Ein Knopf je Ton. Er bleibt beim Neuzeichnen derselbe, der Ton läuft also weiter.
// Verschwindet der Knopf von der Seite, hört der Ton auf.
const tonknoepfe = new Map();
function tonKnopf(adresse) {
  if (tonknoepfe.has(adresse)) return tonknoepfe.get(adresse);
  const ton = new Audio();
  ton.preload = "auto";
  ton.src = adresse;
  const balken = el("span", { class: "balken" });
  const text = el("span", {}, "");
  const knopf = el("button", { type: "button", class: "ton", onclick: () => {
    if (!ton.paused) return ton.pause();
    for (const k of tonknoepfe.values()) if (k !== knopf) k.anhalten();
    ton.play().catch((e) => { if (e.name !== "AbortError") text.textContent = "Der Ton lässt sich hier nicht abspielen"; });
  } }, balken, text);
  const auffrischen = () => {
    text.textContent = ton.paused ? "▶ Ton abspielen" : "❚❚ Ton anhalten";
    balken.style.width = (ton.duration ? (100 * ton.currentTime) / ton.duration : 0) + "%";
    if (!ton.paused && !knopf.isConnected) knopf.anhalten();
  };
  knopf.anhalten = () => { ton.pause(); if (ton.currentTime) ton.currentTime = 0; };
  for (const e of ["play", "pause", "timeupdate", "ended"]) ton.addEventListener(e, auffrischen);
  auffrischen();
  tonknoepfe.set(adresse, knopf);
  return knopf;
}

function tonZurFrage(f) {
  if (f.ton) return tonKnopf(f.ton);
  return f.tonVorne && !geloest(f) && el("p", { class: "leise" }, "🔊 Hör gut zu, der Ton kommt von vorne.");
}

// ---------- Beamer und Lehrkraft ----------

function ordnungsbereich(f, anzahl) {
  const zuordnen = f.typ === "zuordnen";
  if (!geloest(f)) {
    const texte = verteilung(f, anzahl);
    if (!zuordnen) return texte;
    return el("div", { class: "paare-offen" }, el("ul", { class: "links" }, f.links.map((l) => el("li", {}, l))), texte);
  }
  return el("ol", { class: "antworten folge" }, f.folge.map((text, i) => {
    const n = f.verteilung ? f.verteilung[i] : 0;
    const balken = el("span", { class: "balken" });
    balken.style.width = (anzahl ? (100 * n) / anzahl : 0) + "%";
    return el("li", { class: "antwort richtig farbe" + i }, balken,
      !zuordnen && el("span", { class: "marke" }, i + 1),
      el("span", { class: "text" }, zuordnen && f.links[i], zuordnen && el("span", { class: "pfeil" }, " → "), text),
      el("span", { class: "ergebnis" }, n + " richtig"));
  }));
}

// ---------- Schülergeräte: antippen statt ziehen, das klappt auf jedem Gerät ----------

let aktivesPaar = 0;

// auswahl ist die Liste der gezeigten Nummern und wird hier verändert, neu() zeichnet danach neu.
function ordnenAntwort(f, auswahl, neu) {
  return f.typ === "zuordnen" ? zuordnenAntwort(f, auswahl, neu) : reihenfolgeAntwort(f, auswahl, neu);
}

// Offene Stellen gehen als -1 zum Server
const ordnenWahl = (f, auswahl) => f.antworten.map((_, i) => (auswahl[i] === undefined ? -1 : auswahl[i]));
function ordnenVomServer(f, wahl) {
  const liste = (wahl || []).map((w) => (w < 0 ? undefined : w));
  return f.typ === "reihenfolge" ? liste.filter((w) => w !== undefined) : liste;
}

const ordnenFertig = (f, auswahl) => f.antworten.every((_, i) => auswahl.includes(i));

function reihenfolgeAntwort(f, auswahl, neu) {
  const rest = f.antworten.map((_, i) => i).filter((i) => !auswahl.includes(i));
  const knopf = (i, stelle) => el("button", {
    type: "button", class: "antwort farbe" + i + (stelle ? " gesetzt" : ""), "aria-pressed": String(Boolean(stelle)),
    "aria-label": stelle ? "Platz " + stelle + ": " + f.antworten[i] + ", wieder herausnehmen" : f.antworten[i],
    onclick: () => {
      if (stelle) auswahl.splice(stelle - 1, 1);
      else {
        auswahl.push(i);
        if (rest.length === 2) auswahl.push(rest.find((x) => x !== i)); // der letzte Platz ergibt sich
      }
      neu();
    },
  }, el("span", { class: "marke" }, stelle || buchstabe(i)), el("span", { class: "text" }, f.antworten[i]), stelle && el("span", { class: "weg" }, "✕"));
  return el("div", {},
    auswahl.length > 0 && el("div", { class: "antworten" }, auswahl.map((i, n) => knopf(i, n + 1))),
    auswahl.length > 0 && rest.length > 0 && el("p", { class: "leise" }, "Was kommt als Nächstes?"),
    rest.length > 0 && el("div", { class: "antworten" }, rest.map((i) => knopf(i))));
}

function zuordnenAntwort(f, auswahl, neu) {
  const n = f.links.length;
  const frei = () => { for (let i = 0; i < n; i++) if (auswahl[i] === undefined) return i; return -1; };
  if (aktivesPaar >= n || auswahl[aktivesPaar] !== undefined && frei() >= 0) aktivesPaar = frei() < 0 ? 0 : frei();
  const fertig = frei() < 0;
  return el("div", { class: "zuordnen" },
    el("div", { class: "paare" }, f.links.map((links, i) => {
      const w = auswahl[i];
      return el("button", {
        type: "button", class: "paar" + (i === aktivesPaar && !fertig ? " aktiv" : ""), "aria-pressed": String(i === aktivesPaar && !fertig),
        "aria-label": links + (w === undefined ? ", noch offen" : " gehört zu " + f.antworten[w] + ", wieder lösen"),
        onclick: () => { auswahl[i] = undefined; aktivesPaar = i; neu(); },
      }, el("span", { class: "text" }, links),
        w === undefined ? el("span", { class: "luecke" }, i === aktivesPaar ? "?" : "")
          : el("span", { class: "partner farbe" + w }, f.antworten[w]));
    })),
    !fertig && el("p", {}, "Was gehört zu ", el("strong", {}, f.links[aktivesPaar]), "?"),
    !fertig && el("div", { class: "auswahl" }, f.antworten.map((text, i) => !auswahl.includes(i) && el("button", {
      type: "button", class: "partner farbe" + i,
      onclick: () => {
        auswahl[aktivesPaar] = i;
        const offen = f.antworten.map((_, x) => x).filter((x) => !auswahl.includes(x));
        if (offen.length === 1) auswahl[frei()] = offen[0]; // das letzte Paar ergibt sich
        neu();
      },
    }, text))));
}

// Auflösung auf dem Schülergerät: jede Stelle mit der eigenen Antwort
function ordnenAufloesung(f, meine) {
  const zuordnen = f.typ === "zuordnen";
  return el("ol", { class: "antworten folge" }, f.folge.map((text, i) => {
    const eigen = f.antworten[meine[i]] || null;
    const gut = eigen === text;
    return el("li", { class: "antwort farbe" + i + (gut ? " richtig" : " falsch") },
      !zuordnen && el("span", { class: "marke" }, i + 1),
      el("span", { class: "text" }, zuordnen && f.links[i], zuordnen && el("span", { class: "pfeil" }, " → "), text,
        eigen !== null && !gut && el("span", { class: "eigen" }, "Deine Antwort: " + eigen)),
      gut && el("span", { class: "ergebnis haken" }, "✓"));
  }));
}

const ordnenStellen = (f, meine) => f.folge.filter((text, i) => f.antworten[meine[i]] === text).length;
