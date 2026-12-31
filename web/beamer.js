"use strict";
verbinden(demo ? demoLive("beamer") : "/api/beamer/live", (a) => regie(a, zeichnen));

function zeichnen(a) {
  if (a.phase === "bereit") {
    return zeigen(kopf(a, "Klassenquiz"), el("section", { class: "mitte" }, el("h1", {}, "Gleich geht es los"),
      el("p", {}, "Es ist noch kein Quiz gestartet.")));
  }
  if (a.phase === "warten") return warten(a);
  if (a.phase === "einreichen") {
    return zeigen(einladung(a, "/api/qr.svg?einreichen&code=",
      el("h1", {}, "Reicht eure eigenen Fragen ein!"), a.titel && el("p", {}, el("strong", {}, a.titel)),
      el("p", { class: "leise" }, a.anzahl ? mehrzahl(a.anzahl, "Frage wartet", "Fragen warten") + " auf die Prüfung" : "Noch ist keine Frage da.")));
  }
  if (a.phase === "zwischenstand") {
    const liste = a.rangliste || [];
    return zeigen(kopf(a, a.titel), el("div", { class: "mit-uhr standkopf" }, el("h1", {}, "Zwischenstand"), weiterUhr(a, "Nächste Frage in")), staende(liste),
      a.anzahl > liste.length && el("p", { class: "fuss leise" }, "Deinen Platz siehst du auf deinem Gerät."));
  }
  if (a.phase === "siegerehrung") return zeigen(kopf(a, a.titel), el("h1", { class: "zentriert" }, "Siegerehrung"), podest(a.podest, a.gesucht));
  if (a.phase === "ende") {
    return zeigen(kopf(a, a.titel), el("h1", { class: "zentriert" }, a.podest ? "Herzlichen Glückwunsch!" : "Geschafft!"),
      tabelle(a.rangliste));
  }
  const f = a.frage;
  const anteil = el("span");
  anteil.style.width = (a.anzahl ? (100 * a.geantwortet) / a.anzahl : 0) + "%";
  zeigen(
    kopf(a, "Frage " + (f.nr + 1) + " von " + f.von, true),
    fortschritt(f.nr, f.von),
    el("div", { class: "mit-uhr" }, el("h1", { class: "frage" + lang(f.text, 90) }, f.text), uhr(f)),
    el("div", { class: "buehne" },
      f.mehrere && el("p", { class: "leise" }, "Mehrere Antworten sind richtig."),
      zumOrdnen(f) && !geloest(f) && el("p", { class: "leise" }, aufgabe(f)),
      tonZurFrage(f),
      f.bild ? el("div", { class: "mit-bild" }, bildZurFrage(f), antwortbereich(f, a.geantwortet)) : antwortbereich(f, a.geantwortet), erklaerung(f)),
    el("div", { class: "fuss stimmen" }, el("span", {}, a.weiterUm ? "Alle haben geantwortet, gleich kommt die Lösung." : ergebnissatz(f, a.geantwortet, a.anzahl)),
      !geloest(f) && el("span", { class: "spur", "aria-hidden": "true" }, anteil)));
}

const ohneHttp = (adresse) => adresse.replace(/^http:\/\//, "");

function kopf(a, links, mitmachen) {
  return el("header", { class: "kopf" }, el("strong", {}, links), el("span", { class: "schub" }),
    mitmachen && a.adresse && el("span", {}, "Mitmachen: ", el("strong", {}, ohneHttp(a.adresse)), " · Code ", el("strong", {}, a.code)),
    toene.freigabe(), modusKnopf());
}

function einladung(a, qr, ...rechts) {
  return el("div", { class: "geteilt" },
    el("section", { class: "einladung" },
      a.adresse ? [el("img", { class: "qr", src: qr + a.code, alt: "QR-Code zum Mitmachen" }),
        el("p", {}, "Scannen oder im Browser öffnen:"),
        // Eine lange Adresse bricht nur nach einem Schrägstrich um
        el("p", { class: "adresse" }, ohneHttp(a.adresse).split(/(?<=\/)/).flatMap((teil) => [teil, el("wbr")]))] : keinNetz(),
      el("p", {}, "Code ", el("strong", { class: "code" }, a.code))),
    el("section", { class: "dabei" }, rechts, toene.freigabe(), modusKnopf()));
}

function warten(a) {
  const namen = a.teilnehmer || [];
  zeigen(einladung(a, "/api/qr.svg?code=",
    el("h1", { class: lang(a.titel, 40) }, a.titel),
    el("p", { class: "leise" }, mehrzahl(a.fragen, "Frage", "Fragen") + "." + (a.tempoMax ? " " + tempoHinweis(a) : "")),
    a.klasse && el("p", {}, "Klasse " + a.klasse + ": In der Schulapp-Zentrale das Klassenquiz antippen, dann geht es ohne Code."),
    el("p", {}, el("strong", {}, namen.length ? mehrzahl(a.anzahl, "ist", "sind") + " dabei" : "Noch ist niemand dabei.")),
    el("ul", { class: "namen" + (namen.length > 20 ? " viele" : "") }, namen.map((t) => el("li", {}, t.name)))));
}
