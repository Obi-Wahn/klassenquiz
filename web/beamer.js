"use strict";
verbinden("/api/beamer/live", (a) => {
  if (a.phase === "bereit") {
    return zeigen(el("section", { class: "mitte" }, el("h1", {}, "Gleich geht es los"),
      el("p", {}, "Es ist noch kein Quiz gestartet.")));
  }
  if (a.phase === "warten") return warten(a);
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
    el("h1", { class: "frage" }, f.text),
    f.mehrere && el("p", { class: "leise" }, "Mehrere Antworten sind richtig."),
    verteilung(f, a.geantwortet),
    el("p", { class: "fuss" }, f.richtig
      ? f.allesRichtig + " von " + a.geantwortet + " haben es richtig"
      : a.geantwortet + " von " + a.anzahl + " haben geantwortet"));
});

const ohneHttp = (adresse) => adresse.replace(/^http:\/\//, "");

function warten(a) {
  const namen = a.teilnehmer || [];
  zeigen(
    el("h1", {}, a.titel),
    el("div", { class: "einladung" },
      el("img", { class: "qr", src: "/api/qr.svg?code=" + a.code, alt: "QR-Code zum Mitmachen" }),
      el("div", {},
        el("p", {}, "QR-Code scannen oder im Browser öffnen:"),
        el("p", { class: "adresse" }, ohneHttp(a.adresse)),
        el("p", {}, "Code"),
        el("p", { class: "code" }, a.code))),
    el("p", { class: "leise" }, namen.length ? mehrzahl(a.anzahl, "ist", "sind") + " dabei" : "Noch ist niemand dabei."),
    el("ul", { class: "namen" }, namen.map((t) => el("li", {}, t.name))));
}
