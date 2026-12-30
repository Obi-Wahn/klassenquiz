"use strict";
// Kein crypto.randomUUID, navigator.clipboard o. ä.: Das gibt es über http:// im Schulnetz nicht.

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
  document.getElementById("seite").replaceChildren(...kinder.flat().filter(Boolean));
}

const buchstabe = (i) => "ABCDEF"[i];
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
  if (!antwort.ok) throw new Error(inhalt.fehler || "Das hat nicht geklappt.");
  return inhalt;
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

// Antworten als Balken mit Lösung (Beamer und Lehrkraft)
function verteilung(frage, anzahl) {
  return el("ol", { class: "antworten" }, frage.antworten.map((text, i) => {
    const offen = !frage.richtig;
    const richtig = !offen && frage.richtig.includes(i);
    const n = frage.verteilung ? frage.verteilung[i] : 0;
    const balken = el("span", { class: "balken" });
    balken.style.width = (offen || !anzahl ? 0 : (100 * n) / anzahl) + "%";
    return el("li", { class: "antwort farbe" + i + (offen ? "" : richtig ? " richtig" : " falsch") },
      balken,
      el("span", { class: "marke" }, buchstabe(i)),
      el("span", { class: "text" }, text),
      !offen && el("span", { class: "ergebnis" }, richtig && el("span", { class: "haken" }, "✓ richtig"), " " + n));
  }));
}
