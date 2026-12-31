"use strict";
// Zwischenstand, Siegerehrung und Tabelle

// Mit fragen steht zusätzlich „x von y richtig“ dabei.
function tabelle(liste, fragen) {
  if (!liste || !liste.length) return false;
  return el("ol", { class: "rangliste" + (liste.length > 10 ? " lang" : "") + (liste.length > 16 ? " voll" : "") }, nacheinander(liste.map((r) =>
    el("li", { class: r.punkte ? "platz" + r.platz : "" },
      el("span", { class: "rang" }, r.platz),
      el("span", { class: "text" }, r.name),
      fragen && el("span", { class: "leise" }, r.richtig + " von " + fragen + " richtig"),
      el("strong", {}, mehrzahl(r.punkte, "Punkt", "Punkte"))))));
}

// Zwischenstand am Beamer: Balken im Verhältnis zum ersten Platz
function staende(liste) {
  const meiste = Math.max(1, ...liste.map((r) => r.punkte));
  return el("ol", { class: "staende" }, nacheinander(liste.map((r) => {
    const balken = el("span");
    balken.style.width = (100 * r.punkte) / meiste + "%";
    return el("li", { class: r.punkte ? "platz" + r.platz : "" }, el("span", { class: "rang" }, r.platz),
      el("span", { class: "text" }, r.name), el("span", { class: "spur", "aria-hidden": "true" }, balken),
      el("strong", {}, mehrzahl(r.punkte, "Punkt", "Punkte")));
  }).reverse()).reverse());
}

// Podest mit den schon gezeigten Plätzen: 2 links, 1 in der Mitte, 3 rechts.
// gesucht: Für diesen Platz läuft gerade der Trommelwirbel.
function podest(liste, gesucht) {
  if (!liste) return false;
  return el("div", { class: "podest" }, [2, 1, 3].map((platz) => {
    const hier = liste.filter((r) => r.platz === platz);
    return el("div", { class: "stufe platz" + platz + (platz === gesucht ? " gesucht" : "") },
      el("div", { class: "geehrte" + (hier.length > 3 ? " viele" : "") }, platz === gesucht ? el("div", { class: "fragezeichen", "aria-hidden": "true" }, "?") : hier.map((r) => el("div", {}, r.name))),
      el("div", { class: "sockel" }, el("span", { class: "rang" }, platz + "."),
        hier.length > 0 && el("span", {}, mehrzahl(hier[0].punkte, "Punkt", "Punkte"))));
  }));
}

function meinPlatz(ich) {
  return el("p", { class: "gross" }, "Platz " + ich.platz + " · " + mehrzahl(ich.punkte, "Punkt", "Punkte"));
}
