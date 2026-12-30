"use strict";
// Auswertung am Ende, nur für die Lehrkraft. Die Reihenfolge (schwerste zuerst) kommt vom Server.
function auswertung(liste) {
  if (!liste || !liste.some((w) => w.geantwortet)) return false;
  return el("section", { class: "auswertung" },
    el("h2", {}, "Welche Fragen fielen schwer?"),
    el("p", { class: "leise" }, "Die schwerste steht oben. Diese Übersicht siehst nur du."),
    el("ol", {}, liste.map(auswertungZeile)),
    el("p", {}, el("a", { class: "knopf", href: "/api/lehrkraft/auswertung.csv", download: true }, "Als Datei ohne Namen herunterladen")),
    el("p", { class: "leise" }, "Die Tabelle öffnet sich in Excel, Numbers oder LibreOffice. Ohne Herunterladen ist die Auswertung nach „Fertig“ weg."));
}

function auswertungZeile(w) {
  const mitQuote = !w.nurSchaetzung && w.geantwortet > 0;
  const prozent = mitQuote && Math.round((100 * w.richtig) / w.geantwortet);
  const fuellung = el("span");
  fuellung.style.width = prozent + "%";
  return el("li", {},
    el("div", { class: "auswertung-kopf" },
      el("span", { class: "text" }, el("span", { class: "leise" }, "Frage " + (w.nr + 1) + " "), el("strong", {}, w.text)),
      mitQuote && el("strong", {}, prozent + " % richtig")),
    mitQuote && el("div", { class: "quote", "aria-hidden": "true" }, fuellung),
    el("p", { class: "leise" }, [
      !w.geantwortet ? "Niemand hat geantwortet" : mitQuote ? w.richtig + " von " + w.geantwortet + " richtig"
        : mehrzahl(w.geantwortet, "Schätzung", "Schätzungen"),
      w.geantwortet > 0 && w.ohne > 0 && w.ohne + " ohne Antwort",
      "Lösung: " + w.loesung,
      w.mitte && "mittlere Schätzung: " + w.mitte,
    ].filter(Boolean).join(" · ")),
    w.fehler && el("p", {}, "Häufigster Fehler: ", el("strong", {}, w.fehler), " (" + w.fehlerAnzahl + "-mal)"));
}
