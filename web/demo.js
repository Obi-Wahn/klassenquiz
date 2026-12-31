"use strict";
// Demo: Die Lehrkraft geht ein Quiz allein durch. Beamer und Schülergerät sind die echten Seiten,
// in einem Rahmen mit echter Bildschirmgröße, der als Ganzes verkleinert wird. So stimmen Umbrüche und Schrift.

const adresse = new URLSearchParams(location.search);
const datei = adresse.get("datei") || "";
const geraete = { quer: ["iPad quer", 1080, 810], hoch: ["iPad hochkant", 810, 1080], handy: ["Handy", 390, 760] };

let kennung = "", fragen = [], stand = null;
let zeige = "beides";
let geraet = "quer";
let unterwegs = false;

function rahmen(titel, seite) {
  const fenster = el("iframe", { title: titel, src: seite + "?demo=" + encodeURIComponent(kennung) });
  const flaeche = el("div", { class: "bildschirm" }, fenster);
  return { fenster, flaeche };
}

// So groß wie möglich, ohne dass die Knöpfe unten aus dem Bild rutschen
function anpassen({ fenster, flaeche }, breite, hoehe) {
  const platz = flaeche.parentElement.clientWidth;
  if (!platz) return; // gerade ausgeblendet
  const faktor = Math.min(1, platz / breite, Math.max(260, innerHeight - 372) / hoehe);
  fenster.style.width = breite + "px";
  fenster.style.height = hoehe + "px";
  fenster.style.transform = "scale(" + faktor + ")";
  flaeche.style.width = breite * faktor + "px";
  flaeche.style.height = hoehe * faktor + "px";
}

async function zeigeFrage(ziel) {
  if (unterwegs) return;
  unterwegs = true;
  meldung.textContent = "";
  try {
    stand = await senden("/api/lehrkraft/demo/zeigen", { demo: kennung, ...ziel });
    zeichnen();
  } catch (f) { meldung.textContent = f.message; }
  unterwegs = false;
}

function weiter() {
  if (!stand.loesung) return zeigeFrage({ nr: stand.nr, loesung: true });
  if (stand.nr + 1 < fragen.length) return zeigeFrage({ nr: stand.nr + 1 });
}
function zurueck() {
  if (stand.loesung) return zeigeFrage({ nr: stand.nr });
  if (stand.nr > 0) return zeigeFrage({ nr: stand.nr - 1, loesung: true });
}

const meldung = el("p", { class: "fehler", role: "alert" });
const liste = el("nav", { class: "demofragen", "aria-label": "Fragen" });
const angaben = el("div", { class: "demoangaben" });
const knopfZurueck = el("button", { type: "button", onclick: zurueck }, "← Zurück");
const knopfWeiter = el("button", { type: "button", class: "haupt", onclick: weiter });
const fertig = el("a", { class: "knopf haupt", href: "/lehrkraft" }, "Demo beenden");
const bearbeiten = el("a", { class: "knopf klein" }, "Diese Frage bearbeiten");

function zeichnen() {
  const f = fragen[stand.nr], letzte = stand.nr + 1 === fragen.length;
  liste.replaceChildren(...fragen.map((frage, i) => el("button", {
    type: "button", class: "klein", "aria-current": i === stand.nr && "true", "aria-label": "Frage " + (i + 1) + ": " + frage.text, title: frage.text,
    onclick: () => zeigeFrage({ nr: i }),
  }, i + 1)));
  const aufdecken = stand.teile > 0 && !stand.loesung;
  angaben.replaceChildren(...[
    el("p", { class: "leise", role: "status" }, "Frage " + (stand.nr + 1) + " von " + fragen.length + (stand.loesung ? ", Lösung" : "") + " · "
      + (f.zeit ? "Zeitlimit " + f.zeit + " Sekunden" : "ohne Zeitlimit")),
    stand.loesung && (f.loesungen || []).length > 1 && el("p", {}, "Beim Eintippen gelten: ", el("strong", {}, f.loesungen.join(" / "))),
    aufdecken && el("p", { class: "leise" }, stand.aufgedeckt + " von " + stand.teile + " Teilen sichtbar"),
    aufdecken && stand.aufgedeckt < stand.teile && el("button", { type: "button", class: "klein", onclick: () => zeigeFrage({ nr: stand.nr, aufgedeckt: stand.aufgedeckt + 1 }) }, "Nächstes Teil"),
    aufdecken && stand.aufgedeckt < stand.teile && el("button", { type: "button", class: "klein", onclick: () => zeigeFrage({ nr: stand.nr, aufgedeckt: stand.teile }) }, "Ganzes Bild"),
    bearbeiten,
  ].filter(Boolean));
  knopfZurueck.disabled = !stand.nr && !stand.loesung;
  knopfWeiter.textContent = stand.loesung ? "Nächste Frage" : "Lösung zeigen";
  const amEnde = letzte && stand.loesung;
  const hatteFokus = document.activeElement === knopfWeiter;
  knopfWeiter.hidden = amEnde;
  fertig.hidden = !amEnde;
  if (amEnde && hatteFokus) fertig.focus();
  bearbeiten.href = "/lehrkraft/editor?" + new URLSearchParams({ datei, frage: stand.nr + 1 });
  // Nach dem Neuladen geht es bei derselben Frage weiter
  history.replaceState(null, "", "/lehrkraft/demo?" + new URLSearchParams({ datei, frage: stand.nr + 1 }));
}

function aufbauen(titel) {
  const beamer = rahmen("Beamer", "/beamer"), schueler = rahmen("Schülergerät", "/schueler");
  const feld = el("select", { id: "geraet", "aria-label": "Gerät", onchange: () => { geraet = feld.value; groessen(); } },
    Object.entries(geraete).map(([wert, [name]]) => el("option", { value: wert }, name)));
  const vorne = el("section", { "aria-label": "Beamer" },
    el("div", { class: "titelzeile" }, el("h2", {}, "Beamer"),
      el("a", { href: "/beamer?demo=" + encodeURIComponent(kennung), target: "klassenquiz-demo" }, "In eigenem Fenster ↗")),
    beamer.flaeche);
  const hinten = el("section", { "aria-label": "Schülergerät" },
    el("div", { class: "titelzeile" }, el("h2", {}, "Schülergerät"), feld), schueler.flaeche);
  const beide = el("div", { class: "demobilder" }, vorne, hinten);
  function groessen() {
    anpassen(beamer, 1280, 720);
    anpassen(schueler, ...geraete[geraet].slice(1));
  }
  const wahl = [["beides", "Beides"], ["beamer", "Beamer"], ["schueler", "Schülergerät"]].map(([wert, name]) =>
    el("button", { type: "button", "aria-pressed": String(wert === zeige), onclick: (e) => {
      zeige = wert;
      wahl.forEach((k) => k.setAttribute("aria-pressed", String(k === e.currentTarget)));
      vorne.hidden = zeige === "schueler"; hinten.hidden = zeige === "beamer";
      beide.classList.toggle("einzeln", zeige !== "beides");
      groessen();
    } }, name));
  zeigen(
    el("header", { class: "kopf" }, el("a", { href: "/lehrkraft" }, "← Quizze"), el("span", { class: "name" }, "Demo: " + titel),
      el("span", { class: "schub" }), modusKnopf()),
    el("div", { class: "haupt-teil demoseite" },
      el("p", { class: "leise" }, "So sieht die Klasse dein Quiz. Auf dem Schülergerät kannst du selbst antworten. Hier geht nichts von selbst weiter, und es wird nichts gespeichert."),
      el("div", { class: "demoleiste" }, liste, el("div", { class: "umschalter", role: "group", "aria-label": "Ansicht" }, wahl)),
      beide, angaben, meldung,
      el("div", { class: "aktionen fest" }, knopfZurueck, knopfWeiter, fertig)));
  groessen();
  addEventListener("resize", groessen);
}

document.addEventListener("keydown", (e) => {
  if (!stand || e.altKey || e.ctrlKey || e.metaKey || e.target.closest("select, input")) return;
  if (e.key === "ArrowRight") weiter();
  if (e.key === "ArrowLeft") zurueck();
});

(async () => {
  try {
    const a = await senden("/api/lehrkraft/demo/start", { datei, frage: (Number(adresse.get("frage")) || 1) - 1 });
    kennung = a.demo; fragen = a.fragen; stand = a.stand;
    aufbauen(a.titel);
    zeichnen();
  } catch (f) {
    zeigen(el("h1", {}, "Die Demo lässt sich nicht öffnen"), el("p", { class: "fehler" }, f.message),
      el("p", {}, el("a", { class: "knopf", href: "/lehrkraft" }, "← Zur Quiz-Auswahl")));
  }
})();
