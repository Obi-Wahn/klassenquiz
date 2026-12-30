"use strict";
let ansicht = null;
let meldung = "";
let sicher = ""; // Knopf, der auf die Bestätigung wartet

// Beim Start öffnet das Programm die Seite mit einem Einmal-Schlüssel hinter #
const schluessel = (location.hash.match(/^#k=([A-Z0-9]+)$/) || [])[1];
if (schluessel) history.replaceState(null, "", location.pathname);
const angemeldet = schluessel
  ? senden("/api/lehrkraft/anmelden", { schluessel }).catch(() => {})
  : Promise.resolve();

let live;
angemeldet.then(() => {
  live = verbinden("/api/lehrkraft/live", (a) => {
    if (!ansicht || ansicht.stand !== a.stand || ansicht.phase !== a.phase) { sicher = ""; meldung = ""; }
    ansicht = a;
    zeichnen();
  });
});

async function tun(pfad, daten) {
  meldung = "";
  try {
    await senden("/api/lehrkraft/" + pfad, daten);
  } catch (f) {
    meldung = f.message;
    zeichnen();
  }
}

function zeichnen() {
  if (ansicht.phase === "anmelden") return anmelden();
  if (ansicht.phase === "bereit") return bereit(ansicht);
  spiel(ansicht);
}

const fehler = () => meldung && el("p", { class: "fehler", role: "alert" }, meldung);

function anmelden() {
  const feld = el("input", { id: "pin", type: "password", autocomplete: "current-password", required: true });
  const text = el("p", { class: "fehler", role: "alert" });
  zeigen(el("form", {
    class: "karte", onsubmit: async (e) => {
      e.preventDefault();
      text.textContent = "";
      try {
        await senden("/api/lehrkraft/anmelden", { pin: feld.value });
        live.neu();
      } catch (f) { text.textContent = f.message; feld.select(); }
    },
  }, el("h1", {}, "Anmelden als Lehrkraft"), el("label", { for: "pin" }, "PIN"), feld, text,
    el("button", { class: "haupt" }, "Anmelden"),
    el("p", { class: "leise" }, "Die PIN steht beim ersten Start im Programmfenster. In der Schulapp-Zentrale zeigt sie der Knopf „Lehrer-PIN“.")));
  feld.focus();
}

function bereit(a) {
  const quizze = a.quizze || [];
  zeigen(
    el("header", { class: "kopf" }, el("span", {}, "Klassenquiz"),
      el("button", { class: "klein", onclick: () => tun("abmelden") }, "Abmelden")),
    el("h1", {}, "Quiz auswählen"), fehler(),
    el("p", {}, el("a", { class: "knopf haupt", href: "/lehrkraft/editor" }, "＋ Neues Quiz erstellen")),
    a.fehler && el("p", { class: "fehler" }, a.fehler),
    !quizze.length && el("p", {}, "Im Ordner liegt noch kein Quiz."),
    el("ul", { class: "liste" }, quizze.map((q) => el("li", {},
      el("div", {}, el("strong", {}, q.titel),
        el("div", { class: q.fehler ? "fehler" : "leise" }, q.fehler ? q.datei + ": " + q.fehler : mehrzahl(q.fragen, "Frage", "Fragen"))),
      el("div", { class: "rechts" },
        q.lesbar && el("a", { class: "knopf", href: "/lehrkraft/editor?datei=" + encodeURIComponent(q.datei), "aria-label": q.titel + " bearbeiten" }, "Bearbeiten"),
        !q.fehler && el("button", { class: "haupt", "aria-label": q.titel + " starten", onclick: () => tun("start", { datei: q.datei }) }, "Starten"))))),
    el("p", { class: "leise" }, "Die Quizze liegen als Textdateien in diesem Ordner. Von Hand hineingelegte Dateien erscheinen hier nach ein paar Sekunden."),
    el("p", { class: "pfad" }, a.ordner));
}

// Bild aufdecken: Es läuft von selbst, die Lehrkraft kann eingreifen.
function aufdeckknoepfe(a) {
  const f = a.frage;
  if (!f.teile) return false;
  const fertig = f.aufgedeckt >= f.teile;
  return el("div", { class: "aufdecken" },
    el("span", { class: "leise" }, fertig ? "Das ganze Bild ist zu sehen." : f.aufgedeckt + " von " + f.teile + " Teilen sichtbar"
      + (f.takt && !f.angehalten ? ", alle " + mehrzahl(f.takt, "Sekunde", "Sekunden") + " eins mehr" : "")),
    !fertig && el("button", { class: "klein", onclick: () => tun("aufdecken", { stand: a.stand }) }, "Nächstes Teil zeigen"),
    !fertig && f.takt > 0 && el("button", { class: "klein", onclick: () => tun("aufdecken", { stand: a.stand, angehalten: !f.angehalten }) },
      f.angehalten ? "Weiter aufdecken" : "Anhalten"));
}

function spiel(a) {
  const teilnehmer = a.teilnehmer || [];
  const f = a.frage;
  const letzte = f && f.nr + 1 === f.von;
  const naechster = {
    warten: "Erste Frage zeigen", frage: "Auflösen",
    aufloesung: !letzte ? "Zwischenstand zeigen" : a.naechsterPlatz ? "Siegerehrung: Platz " + a.naechsterPlatz + " zeigen" : "Tabelle zeigen",
    zwischenstand: "Nächste Frage",
    siegerehrung: a.naechsterPlatz ? "Platz " + a.naechsterPlatz + " zeigen" : "Tabelle zeigen",
  }[a.phase];
  zeigen(
    el("header", { class: "kopf" }, el("strong", {}, a.titel),
      el("a", { href: "/beamer", target: "klassenquiz-beamer", class: "knopf klein" }, "Beamer-Ansicht öffnen ↗")),
    fehler(),
    a.phase === "warten" && el("section", { class: "karte breit" }, el("p", {}, "Die Klasse macht hier mit:"),
      el("p", { class: "adresse" }, a.adresse.replace(/^http:\/\//, "")),
      el("p", {}, "Code ", el("strong", { class: "code" }, a.code))),
    f && el("section", { class: "karte breit" },
      el("p", { class: "leise" }, "Frage " + (f.nr + 1) + " von " + f.von + (f.mehrere ? " · mehrere Antworten richtig" : "")),
      el("h1", { class: "frage" }, f.text), bildZurFrage(f), aufdeckknoepfe(a), tonZurFrage(f), antwortbereich(f, a.geantwortet),
      el("p", {}, ergebnissatz(f, a.geantwortet, a.anzahl))),
    a.phase === "zwischenstand" && el("h1", {}, "Zwischenstand"),
    a.phase === "siegerehrung" && el("h1", {}, "Siegerehrung"),
    a.phase === "ende" && el("h1", {}, "Ergebnis"),
    podest(a.podest),
    el("div", { class: "aktionen" },
      naechster && el("button", { class: "haupt", onclick: () => tun("weiter", { stand: a.stand }) }, naechster),
      el("button", {
        class: a.phase === "ende" ? "haupt" : "", onclick: () => {
          if (a.phase === "ende" || sicher === "beenden") return tun("beenden");
          sicher = "beenden"; zeichnen();
        },
      }, a.phase === "ende" ? "Fertig, Ergebnisse löschen" : sicher === "beenden" ? "Wirklich abbrechen und alles löschen?" : "Quiz abbrechen")),
    tabelle(a.rangliste, a.phase === "ende" && a.fragen),
    a.phase !== "ende" && el("h2", {}, mehrzahl(a.anzahl, "Teilnehmer", "Teilnehmer")),
    a.phase !== "ende" && el("ul", { class: "liste schmal" }, teilnehmer.map((t) => el("li", {},
      el("span", {}, t.name, !t.verbunden && el("span", { class: "leise" }, " · nicht verbunden")),
      el("span", { class: "rechts" }, t.eingabe && el("span", { class: t.warRichtig ? "haken" : "" }, (t.warRichtig ? "✓ " : "") + t.eingabe),
          t.eingabe && !t.warRichtig && f.typ === "text" && el("button", {
            class: "klein", "aria-label": "Antwort von " + t.name + " gelten lassen",
            onclick: () => tun("gelten", { id: t.id, stand: a.stand }),
          }, "Gelten lassen"),
          a.phase === "frage" && el("span", { class: "leise" }, t.geantwortet ? "✓ geantwortet " : ""),
          el("button", {
            class: "klein", "aria-label": t.name + " entfernen", onclick: () => {
              if (sicher === "weg" + t.id) { sicher = ""; return tun("entfernen", { id: t.id }); }
              sicher = "weg" + t.id; zeichnen();
            },
          }, sicher === "weg" + t.id ? "Wirklich entfernen?" : "Entfernen"))))));
}
