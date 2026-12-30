"use strict";
verbinden("/api/beamer/live", (a) => {
  if (a.phase === "bereit") {
    return zeigen(el("section", { class: "mitte" }, el("h1", {}, "Gleich geht es los"),
      el("p", {}, "Es ist noch kein Quiz gestartet.")));
  }
  if (a.phase === "warten") return warten(a);
  if (a.phase === "einreichen") {
    return zeigen(el("h1", {}, "Reicht eure eigenen Fragen ein!"), a.titel && el("p", {}, el("strong", {}, a.titel)),
      einladung(a, "/api/qr.svg?einreichen&code="),
      el("p", { class: "leise" }, a.anzahl ? mehrzahl(a.anzahl, "Frage wartet", "Fragen warten") + " auf die Prüfung" : "Noch ist keine Frage da."));
  }
  if (a.phase === "zwischenstand") {
    const liste = a.rangliste || [];
    return zeigen(el("h1", {}, "Zwischenstand"), tabelle(liste),
      a.anzahl > liste.length && el("p", { class: "fuss" }, "Deinen Platz siehst du auf deinem Gerät."));
  }
  if (a.phase === "siegerehrung") return zeigen(el("h1", { class: "zentriert" }, "Siegerehrung"), podest(a.podest));
  if (a.phase === "ende") {
    return zeigen(el("h1", { class: "zentriert" }, a.podest ? "Herzlichen Glückwunsch!" : "Geschafft!"),
      tabelle(a.rangliste));
  }
  const f = a.frage;
  zeigen(
    el("header", { class: "kopf" }, el("span", {}, "Frage " + (f.nr + 1) + " von " + f.von),
      el("span", {}, "Noch dabei sein: ", el("strong", {}, ohneHttp(a.adresse)), " · Code ", el("strong", {}, a.code))),
    el("div", { class: "mit-uhr" }, el("h1", { class: "frage" }, f.text), uhr(f)),
    f.mehrere && el("p", { class: "leise" }, "Mehrere Antworten sind richtig."),
    zumOrdnen(f) && !geloest(f) && el("p", { class: "leise" }, aufgabe(f)),
    tonZurFrage(f),
    el("div", { class: f.bild ? "mit-bild" : "" }, bildZurFrage(f), antwortbereich(f, a.geantwortet)),
    el("p", { class: "fuss" }, ergebnissatz(f, a.geantwortet, a.anzahl)));
});

const ohneHttp = (adresse) => adresse.replace(/^http:\/\//, "");

function einladung(a, qr) {
  return el("div", { class: "einladung" },
    el("img", { class: "qr", src: qr + a.code, alt: "QR-Code zum Mitmachen" }),
    el("div", {},
      el("p", {}, "QR-Code scannen oder im Browser öffnen:"),
      el("p", { class: "adresse" }, ohneHttp(a.adresse)),
      el("p", {}, "Code"),
      el("p", { class: "code" }, a.code)));
}

function warten(a) {
  const namen = a.teilnehmer || [];
  zeigen(
    el("h1", {}, a.titel),
    einladung(a, "/api/qr.svg?code="),
    a.tempoMax && el("p", {}, tempoHinweis(a)),
    el("p", { class: "leise" }, namen.length ? mehrzahl(a.anzahl, "ist", "sind") + " dabei" : "Noch ist niemand dabei."),
    el("ul", { class: "namen" }, namen.map((t) => el("li", {}, t.name))));
}
