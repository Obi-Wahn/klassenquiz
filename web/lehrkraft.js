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

// ---------- Quiz-Auswahl ----------

// Der Filter bleibt, bis das Browserfenster zugeht, auch nach einem Abstecher in den Editor.
const filter = { fach: sessionStorage.getItem("fach") || "", klasse: sessionStorage.getItem("klasse") || "" };
let erfolg = "";
const klassenVon = (q) => (q.klasse ? q.klasse.split(", ") : []);
const gleich = (a, b) => a.toLowerCase() === b.toLowerCase();

function filtern(feld, wert) {
  filter[feld] = wert;
  sessionStorage.setItem(feld, wert);
}

// Alle Werte einmal, „Mathe“ und „mathe“ gelten als gleich, 7 kommt vor 10
function werte(liste) {
  return liste.filter((w, i) => w && liste.findIndex((x) => gleich(x, w)) === i)
    .sort((a, b) => a.localeCompare(b, "de", { numeric: true }));
}

function filterfeld(feld, name, alle, auswahl) {
  if (!auswahl.length) return null;
  const e = el("select", { id: "filter-" + feld, onchange: () => {
    filtern(feld, e.value); erfolg = ""; zeichnen();
    document.getElementById("filter-" + feld).focus();
  } }, el("option", { value: "" }, alle),
    auswahl.map((w) => el("option", { value: w, selected: gleich(w, filter[feld]) }, w)));
  return el("div", {}, el("label", { for: "filter-" + feld }, name), e);
}

async function kopieren(q) {
  meldung = erfolg = "";
  try {
    const neu = await senden("/api/lehrkraft/kopieren", { datei: q.datei });
    location.href = "/lehrkraft/editor?datei=" + encodeURIComponent(neu.datei);
  } catch (f) { meldung = f.message; zeichnen(); }
}

// Eine Textdatei mit einem Fehler lässt sich gleich im Editor berichtigen.
let zumBerichtigen = "";
function berichtigen() {
  sessionStorage.setItem("importtext", zumBerichtigen);
  location.href = "/lehrkraft/editor?import=1";
}

async function importieren(dateien) {
  const fertig = [], schief = [];
  zumBerichtigen = "";
  for (const datei of dateien) {
    try {
      fertig.push("„" + await uebernehmen(datei) + "“");
    } catch (f) {
      schief.push((dateien.length > 1 ? datei.name + ": " : "") + f.message);
      if (f.message.startsWith("In dieser Datei") && !(await datei.slice(0, 2).text()).startsWith("PK")) zumBerichtigen = await datei.text();
    }
  }
  if (fertig.length) { filtern("fach", ""); filtern("klasse", ""); } // sonst ist das neue Quiz vielleicht ausgeblendet
  erfolg = fertig.length ? "✓ Importiert: " + fertig.join(", ") : "";
  meldung = schief.join(" ");
  zeichnen();
}

async function uebernehmen(datei) {
  const antwort = await fetch("/api/lehrkraft/uebernehmen", { method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: datei })
    .catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
  const inhalt = await antwort.json().catch(() => ({}));
  if (!antwort.ok) throw new Error(inhalt.fehler || "Die Datei ließ sich nicht importieren.");
  return inhalt.titel;
}

function quizzeile(q) {
  const adresse = "datei=" + encodeURIComponent(q.datei);
  return el("li", {},
    el("div", {}, el("strong", {}, q.titel),
      el("div", { class: q.fehler ? "fehler" : "leise" }, q.fehler ? q.datei + ": " + q.fehler
        : mehrzahl(q.fragen, "Frage", "Fragen") + (q.klasse ? " · Klasse " + q.klasse : "")),
      el("div", { class: "nebenbei" },
        q.lesbar && el("button", { class: "textknopf", "aria-label": q.titel + " kopieren", onclick: () => kopieren(q) }, "Kopieren"),
        !q.fehler && el("a", { class: "textknopf", href: "/api/lehrkraft/weitergeben?" + adresse, download: "", "aria-label": q.titel + " exportieren" }, "Exportieren"),
        q.lesbar && el("a", { class: "textknopf", href: "/lehrkraft/editor?ansicht=text&" + adresse, "aria-label": q.titel + " als Text öffnen" }, "Als Text"))),
    el("div", { class: "rechts" },
      q.lesbar && el("a", { class: "knopf", href: "/lehrkraft/editor?" + adresse, "aria-label": q.titel + " bearbeiten" }, "Bearbeiten"),
      !q.fehler && el("button", { class: "haupt", "aria-label": q.titel + " starten", onclick: () => tun("start", { datei: q.datei }) }, "Starten")));
}

function bereit(a) {
  const quizze = a.quizze || [];
  const faecher = werte(quizze.map((q) => q.fach));
  const klassen = werte(quizze.flatMap(klassenVon));
  // Das letzte Quiz eines Fachs kann inzwischen gelöscht sein
  if (!faecher.some((f) => gleich(f, filter.fach))) filtern("fach", "");
  if (!klassen.some((k) => gleich(k, filter.klasse))) filtern("klasse", "");
  const sichtbar = quizze.filter((q) => (!filter.fach || gleich(q.fach, filter.fach)) &&
    (!filter.klasse || klassenVon(q).some((k) => gleich(k, filter.klasse))));
  const gruppen = faecher.concat("").map((f) => [f, sichtbar.filter((q) => gleich(q.fach, f))]).filter(([, g]) => g.length);
  const wahl = el("input", { type: "file", id: "importieren", class: "nur-vorlesen", multiple: true, onchange: () => wahl.files.length && importieren([...wahl.files]) });
  const neu = new URLSearchParams(Object.entries(filter).filter(([, w]) => w)).toString();
  zeigen(
    el("header", { class: "kopf" }, el("span", {}, "Klassenquiz"),
      el("button", { class: "klein", onclick: () => tun("abmelden") }, "Abmelden")),
    el("h1", {}, "Quiz auswählen"), fehler(), meldung && zumBerichtigen && el("button", { onclick: berichtigen }, "Als Text öffnen und berichtigen"), erfolg && el("p", { class: "haken", role: "status" }, erfolg),
    el("div", { class: "aktionen dateiwahl" }, el("a", { class: "knopf haupt", href: "/lehrkraft/editor" + (neu && "?" + neu) }, "＋ Neues Quiz erstellen"),
      el("a", { class: "knopf", href: "/lehrkraft/editor?ansicht=text" + (neu && "&" + neu) }, "Als Text schreiben"),
      wahl, el("label", { class: "knopf", for: "importieren" }, "Quiz importieren"),
      el("a", { class: "knopf", href: "/lehrkraft/fragen" }, "Fragen der Klasse" + (a.eingereicht ? ": " + a.eingereicht + " zu prüfen" : " und Fragenpool"))),
    a.einreichen && el("p", { class: "leise" }, "Das Einreichen eigener Fragen ist offen."),
    a.fehler && el("p", { class: "fehler" }, a.fehler),
    !quizze.length && el("p", {}, "Im Ordner liegt noch kein Quiz."),
    (faecher.length || klassen.length) && el("div", { class: "filter" },
      filterfeld("fach", "Fach", "Alle Fächer", faecher), filterfeld("klasse", "Klasse", "Alle Klassen", klassen)),
    quizze.length > 0 && !sichtbar.length && el("p", {}, "Dafür gibt es noch kein Quiz."),
    gruppen.map(([f, g]) => [faecher.length > 0 && el("h2", {}, f || "Ohne Fach"), el("ul", { class: "liste" }, g.map(quizzeile))]).flat(),
    el("p", { class: "leise" }, "„Exportieren“ lädt ein Quiz samt Bildern und Tönen als eine Datei herunter, zum Beispiel für eine Mail an Kollegen. Dort kommt sie mit „Quiz importieren“ in die Liste. Auch einfache Textdateien lassen sich importieren."),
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
      el("div", { class: "mit-uhr" }, el("h1", { class: "frage" }, f.text), uhr(f)), bildZurFrage(f), aufdeckknoepfe(a), tonZurFrage(f), antwortbereich(f, a.geantwortet),
      el("p", {}, ergebnissatz(f, a.geantwortet, a.anzahl))),
    a.phase === "zwischenstand" && el("h1", {}, "Zwischenstand"),
    a.phase === "siegerehrung" && el("h1", {}, "Siegerehrung"),
    a.phase === "ende" && el("h1", {}, "Ergebnis"),
    podest(a.podest),
    el("div", { class: "aktionen" },
      naechster && el("button", { class: "haupt", onclick: () => tun("weiter", { stand: a.stand }) }, naechster),
      f && f.ende && el("button", { onclick: () => tun("uhr-stoppen", { stand: a.stand }) }, "Uhr stoppen"),
      el("button", {
        class: a.phase === "ende" ? "haupt" : "", onclick: () => {
          if ((a.phase === "ende" && !a.uebende) || sicher === "beenden") return tun("beenden");
          sicher = "beenden"; zeichnen();
        },
      }, a.uebende && sicher === "beenden" ? "Wirklich beenden, obwohl noch geübt wird?" : a.phase === "ende" ? "Fertig, Ergebnisse löschen" : sicher === "beenden" ? "Wirklich abbrechen und alles löschen?" : "Quiz abbrechen")),
    a.phase === "ende" && el("p", {}, a.uebende ? mehrzahl(a.uebende, "Kind übt", "Kinder üben") + " gerade auf dem eigenen Gerät. Mit „Fertig“ endet auch das Üben."
      : "Die Kinder können die Fragen jetzt auf ihren Geräten üben, bis du auf „Fertig“ tippst."),
    tabelle(a.rangliste, a.phase === "ende" && a.fragen),
    auswertung(a.auswertung),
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
