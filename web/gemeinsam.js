"use strict";
// Kein crypto.randomUUID, navigator.clipboard o. ä.: Das gibt es über http:// im Schulnetz nicht.

// Kennung der Demo, wenn die Lehrkraft Beamer oder Schülergerät dort ansieht (demo.js), sonst null
const demo = new URLSearchParams(location.search).get("demo");
const demoLive = (seite) => "/api/lehrkraft/demo/live/" + seite + "?demo=" + encodeURIComponent(demo);

// Baut ein Element. Texte kommen immer als Text hinein, nie als HTML.
function el(art, eigenschaften, ...kinder) {
  const e = document.createElement(art);
  for (const [k, v] of Object.entries(eigenschaften || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k.startsWith("on")) e.addEventListener(k.slice(2), v);
    else e.setAttribute(k, v === true ? "" : v);
  }
  for (const kind of kinder.flat()) {
    if (kind !== undefined && kind !== null && kind !== false) e.append(kind);
  }
  return e;
}

function zeigen(...kinder) {
  if (typeof szeneWeiter === "function") szeneWeiter(); // laufende Animation nicht von vorn beginnen
  document.getElementById("seite").replaceChildren(...kinder.flat().filter(Boolean));
}

// Setzt --i auf 0, 1, 2 …, damit Animationen nacheinander starten (effekte.css)
function nacheinander(elemente) {
  elemente.forEach((e, i) => e.style.setProperty("--i", i));
  return elemente;
}

const buchstabe = (i) => "ABCDEF"[i];
// Wie weit das Quiz ist, ein Strich je Frage
function fortschritt(nr, von) {
  return el("div", { class: "fortschritt", "aria-hidden": "true" }, Array.from({ length: von }, (_, i) => el("span", { class: i <= nr ? "da" : "" })));
}

const lang = (text, ab) => (text.length > ab ? " lang" : "");

// Wer aus der Schulapp-Zentrale angemeldet ist, steht in allen Apps gleich da: 👤 Name · Lehrkraft oder nur 👤 Admin.
// Das Zeichen ist je App eigen: hier eine Sprechblase in Gold, wie das Fragezeichen im Symbol.
function kontoSymbol() {
  const vorlage = document.createElement("template");
  vorlage.innerHTML = '<svg class="konto-symbol" viewBox="0 0 24 24" aria-hidden="true"><path class="blase" d="M5.5 1.5h13A4.5 4.5 0 0 1 23 6v8.5a4.5 4.5 0 0 1-4.5 4.5H12l-5 4v-4H5.5A4.5 4.5 0 0 1 1 14.5V6a4.5 4.5 0 0 1 4.5-4.5z"/><path class="figur" d="M12 4a3.1 3.1 0 1 1 0 6.2A3.1 3.1 0 0 1 12 4zM6.3 16.5a5.8 5.8 0 0 1 11.4 0z"/></svg>';
  return vorlage.content.firstChild;
}
function kontoAnzeige(konto) {
  if (konto && konto.admin) return el("span", { class: "konto-wer", title: "Angemeldet als Admin" }, kontoSymbol(), "Admin");
  if (!konto || !konto.name) return false;
  return el("span", { class: "konto-wer", title: "Angemeldet als " + konto.name + ", Lehrkraft" }, kontoSymbol(), el("span", { class: "konto-name" }, konto.name), " · Lehrkraft");
}

// Leiste der Lehrkraft. offene: so viele Fragen der Klasse sind zu prüfen
function leiste(hier, offene, ...rechts) {
  const ziel = (name, adresse, mehr) => el("a", { href: adresse, class: hier === name ? "hier" : "", "aria-current": hier === name && "page" }, name, mehr);
  return el("header", { class: "kopf" }, el("span", { class: "name" }, "Klassenquiz"),
    ziel("Quizze", "/lehrkraft"),
    ziel("Fragen der Klasse", "/lehrkraft/fragen", offene > 0 && [" ", el("span", { class: "zahlmarke" }, offene + " neu")]),
    el("span", { class: "schub" }), modusKnopf(), rechts);
}

// Statt Adresse und QR-Code, wenn der Rechner in keinem Netz ist. Beides kommt danach von selbst.
const keinNetz = () => el("div", { class: "keinnetz", role: "alert" }, el("strong", {}, "Kein Netz gefunden"),
  el("p", {}, "Andere Geräte erreichen das Quiz so nicht. Verbinde den Rechner, auf dem das Quiz läuft, mit dem WLAN. Dann erscheint hier nach ein paar Sekunden die Adresse."));

const mehrzahl = (n, eins, viele) => n + " " + (n === 1 ? eins : viele);

async function senden(pfad, daten) {
  let antwort;
  try {
    antwort = await fetch(pfad, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(daten || {}),
    });
  } catch (e) {
    throw new Error("Keine Verbindung zum Quiz. Bist du noch im richtigen WLAN?");
  }
  const inhalt = await antwort.json().catch(() => ({}));
  if (!antwort.ok) throw Object.assign(new Error(inhalt.fehler || "Das hat nicht geklappt."), { vergeben: inhalt.vergeben });
  return inhalt;
}

// Die Schulapp-Zentrale öffnet das Quiz mit einem Einmal-Schlüssel hinter #. Liefert eine Fehlermeldung oder "".
function ausDerZentrale() {
  const anfang = "#zentrale=";
  // Ist die Seite schon offen, ändert sich beim nächsten Öffnen nur das, was hinter # steht
  addEventListener("hashchange", () => { if (location.hash.startsWith(anfang)) location.reload(); });
  if (!location.hash.startsWith(anfang)) return Promise.resolve("");
  const key = location.hash.slice(anfang.length);
  history.replaceState(null, "", location.pathname + location.search);
  return senden("/api/zentrale/anmelden", { key }).then(() => "", (f) => f.message);
}

// Live-Verbindung. Schläft ein iPad ein, reißt sie ab; der Puls des Servers verrät das.
function verbinden(pfad, beiAnsicht) {
  let quelle, letzterPuls = 0, letzte = null, versuch = 0;
  const hinweis = document.getElementById("verbindung");
  const lebt = () => { letzterPuls = Date.now(); hinweis.hidden = true; };
  function neu() {
    if (quelle) quelle.close();
    letzterPuls = Date.now();
    versuch = Date.now();
    quelle = new EventSource(pfad);
    quelle.onopen = lebt;
    quelle.addEventListener("puls", lebt);
    quelle.addEventListener("uhr", (e) => { if (typeof uhrStellen === "function") uhrStellen(Number(e.data)); });
    quelle.onmessage = (e) => {
      lebt();
      if (e.data === letzte) return; // nach einem Neuaufbau nichts überschreiben
      letzte = e.data;
      beiAnsicht(JSON.parse(e.data));
    };
    quelle.onerror = () => { hinweis.hidden = false; };
  }
  setInterval(() => {
    const zu = quelle.readyState === EventSource.CLOSED && Date.now() - versuch > 2500;
    if (zu || Date.now() - letzterPuls > 25000) { hinweis.hidden = false; neu(); }
  }, 1000);
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden && Date.now() - letzterPuls > 12000) neu();
  });
  neu();
  return { neu: () => { letzte = null; neu(); } };
}

// Das Bild zur Frage. Dasselbe Element bleibt beim Neuzeichnen erhalten, sonst flackert es.
let letztesBild = null, gewuenscht = "";
function bildZurFrage(f) {
  if (!f.bild) return null;
  if (letztesBild && gewuenscht === f.bild) return letztesBild;
  const stamm = f.bild.split("?")[0];
  const aufgedeckt = letztesBild && gewuenscht.split("?")[0] === stamm;
  gewuenscht = f.bild;
  if (aufgedeckt) { // mehr vom selben Bild: erst laden, dann tauschen, sonst flackert es
    const ziel = letztesBild, vorab = new Image(), neu = f.bild;
    vorab.onload = () => { if (gewuenscht === neu) ziel.src = neu; };
    vorab.src = neu;
  } else {
    letztesBild = el("img", { class: "bild", src: f.bild, alt: "Bild zur Frage" });
  }
  return letztesBild;
}

const zumTippen = (f) => f.typ === "schaetzen" || f.typ === "text";

// Lösung einer Schätz- oder Tippfrage
function loesung(f) {
  return el("div", { class: "loesung" }, el("p", { class: "leise" }, "Richtige Antwort"),
    el("p", { class: "gross" }, f.loesung), f.hinweis && el("p", {}, f.hinweis));
}

// Kommt vom Server erst mit der Lösung
const erklaerung = (f) => f.erklaerung && el("p", { class: "erklaerung" + lang(f.erklaerung, 160) }, el("strong", {}, "Erklärung: "), f.erklaerung);

// Was Beamer und Lehrkraft unter der Frage zeigen
function antwortbereich(f, anzahl) {
  if (zumOrdnen(f)) return ordnungsbereich(f, anzahl);
  if (!zumTippen(f)) return verteilung(f, anzahl);
  if (geloest(f)) return loesung(f);
  return el("p", { class: "aufgabe" }, aufgabe(f));
}

function aufgabe(f) {
  if (f.typ === "reihenfolge") return "Tippe die Antworten der Reihe nach an.";
  if (f.typ === "zuordnen") return "Finde zu jedem Begriff den passenden Partner.";
  if (f.typ === "zeitstrahl") return f.links ? "Setze jedes Ereignis an seine Stelle auf dem Zeitstrahl." : "Bringe die Ereignisse in die richtige Reihenfolge, das älteste zuerst.";
  if (f.typ === "text") return "Tippe deine Antwort ein.";
  return "Schätze" + (f.einheit ? " in " + f.einheit : "") + "." +
    (f.amNaechsten ? " Je näher, desto mehr Punkte." : "");
}

function ergebnissatz(f, geantwortet, anzahl) {
  if (!geloest(f)) return geantwortet + " von " + anzahl + " haben geantwortet";
  if (f.amNaechsten) return mehrzahl(geantwortet, "Schätzung", "Schätzungen") + " abgegeben";
  return f.allesRichtig + " von " + geantwortet + (zumOrdnen(f) ? " haben alles richtig" : " haben es richtig");
}

// Antworten als Balken mit Lösung (Beamer und Lehrkraft)
function verteilung(frage, anzahl) {
  const laengste = frage.antworten.reduce((a, b) => (a.length > b.length ? a : b), "");
  const lange = lang(laengste, 45);
  return el("ol", { class: "antworten n" + frage.antworten.length + lange }, nacheinander(frage.antworten.map((text, i) => {
    const offen = !frage.richtig;
    const richtig = !offen && frage.richtig.includes(i);
    const n = frage.verteilung ? frage.verteilung[i] : 0;
    const haken = richtig && el("span", { class: "haken" }, "✓ richtig");
    const balken = el("span", { class: "balken" });
    balken.style.width = (offen || !anzahl ? 0 : (100 * n) / anzahl) + "%";
    return el("li", { class: "antwort farbe" + i + (offen ? "" : richtig ? " richtig" : " falsch") },
      balken,
      el("span", { class: "marke" }, buchstabe(i)),
      // Lange Antworten brauchen die Breite, da steht der Haken darunter
      el("span", { class: "text" }, text, lange && haken && el("span", { class: "darunter" }, haken)),
      !offen && el("span", { class: "ergebnis" }, !lange && haken, " " + n));
  })));
}
