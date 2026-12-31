"use strict";
// Countdown zum Zeitlimit. Der Server schickt seine Uhrzeit mit, denn die Uhren der Geräte gehen oft falsch.
let uhrVersatz = 0;
const uhrStellen = (jetzt) => { uhrVersatz = jetzt - Date.now(); };
const serverZeit = () => Date.now() + uhrVersatz;

let zeitUm = null;     // wird einmal je Frage aufgerufen, wenn die Zeit um ist
let laufendeUhr = null; // { feld, beginn, ende }
let abgelaufen = 0;    // Ende der Frage, für die zeitUm schon lief

function uhr(f) {
  if (!f.ende) { laufendeUhr = null; return null; }
  const feld = el("div", { class: "uhr", role: "timer", "aria-label": "Restzeit in Sekunden" });
  laufendeUhr = { feld, beginn: f.beginn, ende: f.ende };
  uhrZeichnen();
  return feld;
}

// Zwischenstand: So lange dauert es, bis es von selbst weitergeht
function weiterUhr(a, text) {
  const feld = uhr({ beginn: a.weiterAb, ende: a.weiterUm });
  if (!feld) return null;
  feld.classList.add("ruhig");
  feld.setAttribute("aria-label", text + " Sekunden");
  return el("div", { class: "weiteruhr" }, el("span", {}, text), feld);
}

function uhrZeichnen() {
  if (!laufendeUhr) return;
  const { feld, beginn, ende } = laufendeUhr;
  const rest = Math.min(Math.max(0, ende - serverZeit()), ende - beginn);
  const text = String(Math.ceil(rest / 1000));
  if (feld.textContent !== text) feld.textContent = text;
  feld.style.setProperty("--rest", (100 * rest) / (ende - beginn) + "%");
  feld.classList.toggle("knapp", rest <= 5000);
}

setInterval(() => {
  uhrZeichnen();
  if (!laufendeUhr || !laufendeUhr.feld.isConnected) return;
  const { ende } = laufendeUhr;
  if (serverZeit() >= ende && abgelaufen !== ende) {
    abgelaufen = ende;
    if (zeitUm) zeitUm();
  }
}, 100);

const tempoHinweis = (a) => "Wer schnell richtig antwortet, bekommt bis zu " + a.tempoMax + " Punkte extra.";
