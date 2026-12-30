"use strict";
let ansicht = null;
let auswahl = [];      // noch nicht abgeschickte Auswahl bei mehreren richtigen Antworten
let auswahlFrage = "";

const live = verbinden("/api/schueler/live", (a) => {
  // Neue Frage: alte Auswahl vergessen
  const kennung = a.frage ? a.phase + a.frage.nr + a.frage.text : "";
  if (kennung !== auswahlFrage) { auswahl = (a.wahl || []).slice(); auswahlFrage = kennung; }
  ansicht = a;
  zeichnen();
});

function zeichnen(fehler) {
  const a = ansicht;
  switch (a.phase) {
    case "beitreten": return beitreten();
    case "warten":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Du bist dabei!"),
        el("p", {}, "Gleich geht es los. Schau nach vorne.")));
    case "frage": return frage(a, fehler);
    case "aufloesung": return aufloesung(a);
    case "zwischenstand":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Zwischenstand"), meinPlatz(a.ich)));
    case "siegerehrung":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Siegerehrung"), el("p", {}, "Schau nach vorne!")));
    case "ende":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Geschafft!"), meinPlatz(a.ich),
        el("p", {}, a.ich.richtig + " von " + a.fragen + " richtig")));
  }
}

function kopf(a) {
  return el("header", { class: "kopf" }, el("span", {}, a.titel), el("strong", {}, a.name));
}

function beitreten() {
  const code = new URLSearchParams(location.search).get("code") || "";
  const meldung = el("p", { class: "fehler", role: "alert" });
  const feldCode = el("input", { id: "code", inputmode: "numeric", autocomplete: "off", maxlength: 6, required: true, value: code });
  const feldName = el("input", { id: "name", autocomplete: "off", autocapitalize: "words", spellcheck: "false", maxlength: 20, required: true });
  const knopf = el("button", { class: "haupt" }, "Mitmachen");
  zeigen(el("form", {
    class: "karte", onsubmit: async (e) => {
      e.preventDefault();
      knopf.disabled = true;
      meldung.textContent = "";
      try {
        await senden("/api/schueler/beitreten", { code: feldCode.value, name: feldName.value });
        live.neu(); // jetzt mit der Kennung aus dem Keks
      } catch (f) {
        meldung.textContent = f.message;
        knopf.disabled = false;
      }
    },
  },
    el("h1", {}, "Mitmachen beim Quiz"),
    el("label", { for: "code" }, "Code vom Beamer"), feldCode,
    el("label", { for: "name" }, "Dein Spitzname"), feldName,
    meldung, knopf));
  (code ? feldName : feldCode).focus();
}

function frage(a, fehler) {
  const f = a.frage;
  const gesendet = a.wahl || [];
  const mehrere = f.mehrere;
  const gewaehlt = mehrere ? auswahl : gesendet;
  const unveraendert = gesendet.length > 0 && gesendet.join() === auswahl.slice().sort().join();
  const knoepfe = f.antworten.map((text, i) => el("button", {
    type: "button",
    class: "antwort farbe" + i + (gewaehlt.includes(i) ? " gewaehlt" : gewaehlt.length && !mehrere ? " blass" : ""),
    "aria-pressed": String(gewaehlt.includes(i)),
    onclick: () => {
      if (!mehrere) return abschicken(f.nr, [i]);
      auswahl = auswahl.includes(i) ? auswahl.filter((x) => x !== i) : auswahl.concat(i);
      zeichnen();
    },
  }, el("span", { class: "marke" }, buchstabe(i)), el("span", { class: "text" }, text)));
  let status = mehrere ? "Hier sind mehrere Antworten richtig." : "Tippe auf deine Antwort.";
  if (gesendet.length && (!mehrere || unveraendert)) status = "Antwort ist angekommen. Du kannst sie noch ändern.";
  zeigen(kopf(a),
    el("p", { class: "zaehler" }, "Frage " + (f.nr + 1) + " von " + f.von),
    el("h1", { class: "frage" }, f.text),
    el("div", { class: "antworten" + (f.typ === "wahr-falsch" ? " zwei" : "") }, knoepfe),
    mehrere && el("button", { class: "haupt", disabled: !auswahl.length || unveraendert, onclick: () => abschicken(f.nr, auswahl) },
      gesendet.length ? "Änderung abschicken" : "Antwort abschicken"),
    fehler ? el("p", { class: "fehler", role: "alert" }, fehler) : el("p", { class: "status", role: "status" }, status));
}

async function abschicken(nr, wahl) {
  try {
    await senden("/api/schueler/antwort", { frage: nr, wahl });
  } catch (f) {
    if (ansicht.phase === "frage") zeichnen(f.message);
  }
}

function aufloesung(a) {
  const f = a.frage, meine = a.wahl || [];
  const titel = a.warRichtig ? "Richtig!" : meine.length ? "Leider falsch" : "Keine Antwort abgegeben";
  zeigen(kopf(a),
    el("section", { class: "urteil " + (a.warRichtig ? "gut" : "schlecht"), role: "status" }, titel, a.plus && el("div", { class: "plus" }, "+" + mehrzahl(a.plus, "Punkt", "Punkte"))),
    el("h1", { class: "frage" }, f.text),
    el("ol", { class: "antworten" }, f.antworten.map((text, i) => {
      const richtig = f.richtig.includes(i);
      return el("li", { class: "antwort farbe" + i + (richtig ? " richtig" : " falsch") },
        el("span", { class: "marke" }, buchstabe(i)), el("span", { class: "text" }, text),
        el("span", { class: "ergebnis" }, richtig && el("span", { class: "haken" }, "✓ richtig"), meine.includes(i) && " deine Antwort"));
    })));
}
