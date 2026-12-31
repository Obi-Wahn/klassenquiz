"use strict";
let ansicht = null;
let meldung = "";
let sicher = ""; // Knopf, der auf die Bestätigung wartet
let gewechselt = 0; // Schaltet das Quiz von selbst weiter, soll ein Tippen im selben Moment nicht gleich noch einen Schritt auslösen

// Beim Start öffnet das Programm die Seite mit einem Einmal-Schlüssel hinter #
const schluessel = (location.hash.match(/^#k=([A-Z0-9]+)$/) || [])[1];
if (schluessel) history.replaceState(null, "", location.pathname);
let anmeldefehler = "";
const angemeldet = schluessel
  ? senden("/api/lehrkraft/anmelden", { schluessel }).catch(() => {})
  : ausDerZentrale().then((f) => { anmeldefehler = f; });

let live;
angemeldet.then(() => {
  live = verbinden("/api/lehrkraft/live", (a) => {
    if (!ansicht || ansicht.stand !== a.stand || ansicht.phase !== a.phase) { sicher = ""; meldung = ""; zeigeVorab = false; gewechselt = Date.now(); }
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
  const text = el("p", { class: "fehler", role: "alert" }, anmeldefehler);
  zeigen(el("header", { class: "kopf" }, el("span", { class: "name" }, "Klassenquiz"), el("span", { class: "schub" }), modusKnopf()), el("form", {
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

// Eine Gruppe von Filtern mit der Anzahl der Quizze dahinter
function filtergruppe(feld, name, alle, auswahl, zahl) {
  if (!auswahl.length) return null;
  const knopf = (wert, text) => {
    const id = "filter-" + feld + "-" + (auswahl.indexOf(wert) + 1);
    return el("button", { type: "button", class: "filterknopf", id, "aria-pressed": String(gleich(wert, filter[feld])), onclick: () => {
      filtern(feld, wert); erfolg = ""; zeichnen();
      document.getElementById(id).focus();
    } }, el("span", {}, text), el("span", {}, zahl(wert)));
  };
  return el("div", { class: "filtergruppe" }, el("h2", {}, name), knopf("", alle), auswahl.map((w) => knopf(w, w)));
}

async function kopieren(q) {
  meldung = erfolg = "";
  try {
    const neu = await senden("/api/lehrkraft/kopieren", { datei: q.datei });
    location.href = "/lehrkraft/editor?datei=" + encodeURIComponent(neu.datei);
  } catch (f) { meldung = f.message; zeichnen(); }
}

// Der erste Klick fragt nach und lässt das Menü offen. Beim Schließen verfällt die Rückfrage.
function loeschknopf(q) {
  let gefragt = 0;
  const knopf = el("button", { type: "button", onclick: async (e) => {
    if (!gefragt) {
      e.stopPropagation();
      gefragt = Date.now();
      knopf.textContent = "Wirklich löschen?";
      return knopf.classList.add("warnt");
    }
    if (Date.now() - gefragt < 500) return e.stopPropagation(); // ein Doppelklick ist keine Bestätigung
    meldung = erfolg = "";
    try {
      await senden("/api/lehrkraft/loeschen", { datei: q.datei });
      entwurfLoeschen(q.datei);
      erfolg = "✓ Gelöscht: „" + q.titel + "“";
    } catch (f) { meldung = f.message; }
    zeichnen();
  } }, "Löschen");
  const zurueck = () => { gefragt = 0; knopf.textContent = "Löschen"; knopf.classList.remove("warnt"); };
  return { knopf, zurueck };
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

// Was im Editor liegen geblieben ist, zum Beispiel nach einem Absturz
let verwerfen = "";
function entwurfsliste(quizze) {
  const alle = entwuerfe();
  return alle.length > 0 && el("section", { class: "karte entwuerfe", "aria-label": "Entwürfe" },
    el("h2", {}, "Noch nicht gespeichert"),
    el("ul", { class: "liste" }, alle.map((e) => {
      const name = e.quiz.titel || "Neues Quiz ohne Titel", sicher = verwerfen === e.schluessel;
      const neu = !quizze.some((q) => q.datei === e.schluessel);
      return el("li", {},
        el("div", {}, el("div", { class: "quizname" }, name),
          el("div", { class: "leise" }, "Entwurf von " + entwurfZeit(e.zeit) + (neu ? ", neues Quiz" : ", Änderungen an einem Quiz"))),
        el("div", { class: "rechts" },
          el("button", { type: "button", class: sicher ? "sicher" : "", onclick: () => {
            verwerfen = sicher ? "" : e.schluessel;
            if (sicher) entwurfLoeschen(e.schluessel);
            zeichnen();
          } }, sicher ? "Wirklich verwerfen?" : "Verwerfen"),
          el("a", { class: "knopf haupt", href: "/lehrkraft/editor?" + new URLSearchParams(e.quiz.datei ? { datei: e.quiz.datei, entwurf: 1 } : { entwurf: e.schluessel }), "aria-label": name + " weiterschreiben" }, "Weiterschreiben")));
    })));
}

function quizzeile(q) {
  const adresse = "datei=" + encodeURIComponent(q.datei);
  const loeschen = loeschknopf(q);
  const mehr = [
    q.lesbar && el("button", { type: "button", onclick: () => kopieren(q) }, "Kopieren"),
    !q.fehler && el("a", { href: "/api/lehrkraft/weitergeben?" + adresse, download: "" }, "Exportieren"),
    q.lesbar && el("a", { href: "/lehrkraft/editor?ansicht=text&" + adresse }, "Als Text öffnen"),
    loeschen.knopf].filter(Boolean);
  return el("li", {},
    el("div", {}, el("div", { class: "quizname" }, q.titel),
      el("div", { class: q.fehler ? "fehler" : "leise" }, q.fehler ? q.datei + ": " + q.fehler
        : mehrzahl(q.fragen, "Frage", "Fragen") + (q.klasse ? " · Klasse " + q.klasse : ""))),
    el("div", { class: "rechts" },
      el("details", { class: "mehr", ontoggle: (e) => e.target.open || loeschen.zurueck() }, el("summary", { "aria-label": "Mehr zu " + q.titel }, "Mehr …"), el("div", {}, mehr)),
      q.lesbar && el("a", { class: "knopf", href: "/lehrkraft/editor?" + adresse, "aria-label": q.titel + " bearbeiten" }, "Bearbeiten"),
      !q.fehler && el("a", { class: "knopf", href: "/lehrkraft/demo?" + adresse, "aria-label": "Demo von " + q.titel }, "Demo"),
      !q.fehler && el("button", { class: "haupt", "aria-label": q.titel + " starten", onclick: () => tun("start", { datei: q.datei }) }, "Starten")));
}

// Ein Klick daneben, auf einen Eintrag oder Escape schließt das Menü „Mehr …“
document.addEventListener("click", (e) => document.querySelectorAll(".mehr[open]").forEach((m) => {
  if (!m.contains(e.target) || !e.target.closest("summary")) m.open = false;
}));
document.addEventListener("keydown", (e) => {
  const offen = e.key === "Escape" && document.querySelector(".mehr[open]");
  if (offen) { offen.open = false; offen.firstChild.focus(); }
});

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
  const mitFilter = faecher.length + klassen.length > 0;
  zeigen(
    leiste("Quizze", a.eingereicht, kontoAnzeige(a.konto), el("button", { class: "leistenknopf", onclick: () => tun("abmelden") }, "Abmelden")),
    el("div", { class: "geteilt auswahlseite" + (mitFilter ? "" : " ohne-filter") },
      mitFilter && el("aside", { class: "seite", "aria-label": "Filtern" },
        filtergruppe("fach", "Fach", "Alle Fächer", faecher, (f) => quizze.filter((q) => !f || gleich(q.fach, f)).length),
        filtergruppe("klasse", "Klasse", "Alle Klassen", klassen, (k) => quizze.filter((q) => !k || klassenVon(q).some((x) => gleich(x, k))).length)),
      el("section", { class: "haupt-teil" },
        el("div", { class: "titelzeile dateiwahl" }, el("h1", {}, "Deine Quizze"),
          wahl, el("label", { class: "knopf", for: "importieren" }, "Importieren"),
          el("a", { class: "knopf", href: "/lehrkraft/editor?ansicht=text" + (neu && "&" + neu) }, "Als Text schreiben"),
          el("a", { class: "knopf haupt", href: "/lehrkraft/editor" + (neu && "?" + neu) }, "＋ Neues Quiz")),
        fehler(), meldung && zumBerichtigen && el("button", { onclick: berichtigen }, "Als Text öffnen und berichtigen"), erfolg && el("p", { class: "haken", role: "status" }, erfolg),
        entwurfsliste(quizze),
        a.einreichen && el("p", { class: "leise" }, "Das Einreichen eigener Fragen ist offen."),
        a.fehler && el("p", { class: "fehler" }, a.fehler),
        !quizze.length && el("p", {}, "Im Ordner liegt noch kein Quiz."),
        quizze.length > 0 && !sichtbar.length && el("p", {}, "Dafür gibt es noch kein Quiz."),
        gruppen.map(([f, g]) => [faecher.length > 0 && el("h2", {}, f || "Ohne Fach"), el("ul", { class: "liste" }, g.map(quizzeile))]).flat(),
        el("details", { class: "hilfe" }, el("summary", {}, "Weitergeben und Ablageort"),
          el("p", { class: "leise" }, "„Exportieren“ unter „Mehr …“ lädt ein Quiz samt Bildern und Tönen als eine Datei herunter, zum Beispiel für eine Mail an Kollegen. Dort kommt sie mit „Importieren“ in die Liste. Auch einfache Textdateien lassen sich importieren."),
          el("p", { class: "leise" }, "Die Quizze liegen als Textdateien in diesem Ordner. Von Hand hineingelegte Dateien erscheinen hier nach ein paar Sekunden."),
          el("p", { class: "pfad" }, a.ordner)))));
}

// Bild aufdecken: Es läuft von selbst, die Lehrkraft kann eingreifen.
let aufgedecktUm = 0;
function aufdeckknoepfe(a) {
  const f = a.frage;
  if (!f.teile) return false;
  const fertig = f.aufgedeckt >= f.teile;
  return el("div", { class: "aufdecken" },
    el("span", { class: "leise" }, fertig ? "Das ganze Bild ist zu sehen." : f.aufgedeckt + " von " + f.teile + " Teilen sichtbar"
      + (f.takt && !f.angehalten ? ", alle " + mehrzahl(f.takt, "Sekunde", "Sekunden") + " eins mehr" : "")),
    !fertig && el("button", { class: "klein", onclick: () => {
      if (Date.now() - aufgedecktUm < 500) return; // ein Doppelklick deckt nur ein Teil auf
      aufgedecktUm = Date.now();
      tun("aufdecken", { stand: a.stand });
    } }, "Nächstes Teil zeigen"),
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
  const ende = a.phase === "ende";
  const abbruch = a.uebende && sicher === "beenden" ? "Wirklich beenden, obwohl noch geübt wird?" : ende ? "Fertig, Ergebnisse löschen"
    : sicher === "beenden" ? "Wirklich abbrechen und alles löschen?" : "Quiz abbrechen";
  const beenden = el("button", { class: ende ? "haupt" : sicher === "beenden" ? "sicher" : "", onclick: () => {
    if ((ende && !a.uebende) || sicher === "beenden") return tun("beenden");
    sicher = "beenden"; zeichnen();
  } }, abbruch);
  zeigen(
    el("header", { class: "kopf" }, el("span", { class: "name" }, a.titel), !ende && el("span", {}, "Code ", el("strong", {}, a.code)),
      el("span", { class: "schub" }), modusKnopf(), kontoAnzeige(a.konto), el("a", { href: "/beamer", target: "klassenquiz-beamer" }, "Beamer-Ansicht öffnen ↗")),
    el("div", { class: "geteilt laufend" },
      el("section", { class: "haupt-teil steuerung" },
        f && fortschritt(f.nr, f.von),
        fehler(),
        rueckkehrer(a),
        a.phase === "warten" && el("section", {}, el("h1", {}, "Die Klasse macht hier mit"),
          a.adresse ? el("p", { class: "adresse" }, a.adresse.replace(/^http:\/\//, "")) : keinNetz(),
          el("p", {}, "Code ", el("strong", { class: "code" }, a.code)),
          a.adresse && el("p", { class: "leise" }, "Auf dem Beamer steht dazu ein QR-Code zum Scannen."),
          klassenwahl(a)),
        f && el("section", {},
          el("p", { class: "leise" }, "Frage " + (f.nr + 1) + " von " + f.von + (f.mehrere ? " · mehrere Antworten richtig" : "")),
          el("div", { class: "mit-uhr" }, el("h1", { class: "frage" }, f.text), uhr(f)),
          loesungVorab(a), bildZurFrage(f), aufdeckknoepfe(a), tonZurFrage(f), antwortbereich(f, a.geantwortet), erklaerung(f),
          geloest(f) && el("p", {}, ergebnissatz(f, a.geantwortet, a.anzahl))),
        a.phase === "zwischenstand" && el("div", { class: "mit-uhr standkopf" }, el("h1", {}, "Zwischenstand"), weiterUhr(a, "Nächste Frage in")),
        a.pausiert && !ende && el("p", { class: "leise", role: "status" }, "Pausiert: Es geht nur von Hand weiter."),
        a.phase === "frage" && a.weiterUm && el("p", { class: "haken", role: "status" }, "Alle haben geantwortet. Gleich kommt die Auflösung."),
        a.phase === "siegerehrung" && el("h1", {}, "Siegerehrung"),
        ende && el("h1", {}, "Ergebnis"),
        podest(a.podest),
        ende && el("p", {}, a.uebende ? mehrzahl(a.uebende, "Kind übt", "Kinder üben") + " gerade auf dem eigenen Gerät. Mit „Fertig“ endet auch das Üben."
          : "Die Kinder können die Fragen jetzt auf ihren Geräten üben, bis du auf „Fertig“ tippst."),
        !ende && tabelle(a.rangliste),
        auswertung(a.auswertung),
        el("div", { class: "aktionen fest" }, beenden,
          f && f.ende && el("button", { onclick: () => tun("uhr-stoppen", { stand: a.stand }) }, "Uhr stoppen"),
          (a.pausiert || a.weiterUm) && el("button", { onclick: () => tun("pausieren", { pausiert: !a.pausiert }) }, a.pausiert ? "Automatik fortsetzen" : "Pausieren"),
          naechster && el("button", { class: "haupt", onclick: () => Date.now() - gewechselt > 500 && tun("weiter", { stand: a.stand }) }, naechster))),
      el("aside", { class: "seite" }, ende ? [el("h2", {}, "Tabelle"), tabelle(a.rangliste, a.fragen)] : teilnehmerliste(a), !ende && effektschalter(a))));
}

// Knöpfe statt Auswahlliste: Die Liste ginge bei jeder neuen Antwort der Klasse wieder zu
function wartezeit(feld, jetzt, text, sekunden) {
  if (jetzt && !sekunden.includes(jetzt)) sekunden = sekunden.concat(jetzt).sort((a, b) => a - b);
  return el("div", { class: "wartezeit", role: "group", "aria-label": text }, el("p", {}, text),
    [0].concat(sekunden).map((s) => el("button", { type: "button", class: "klein", "aria-pressed": String(s === jetzt),
      onclick: () => tun("effekte", { [feld]: s }) }, s ? s + " s" : "Aus")));
}

function effektschalter(a) {
  const knopf = (feld, an, text) => el("button", { type: "button", class: "klein", "aria-pressed": String(Boolean(an)),
    onclick: () => tun("effekte", { [feld]: !an }) }, text + (an ? " an" : " aus"));
  return el("div", { class: "effektschalter" }, el("h2", {}, "Von selbst weiter"),
    wartezeit("aufloesen", a.autoAufloesen || 0, "Auflösen, wenn alle verbundenen Geräte geantwortet haben, nach", [3, 5, 10]),
    wartezeit("weiter", a.autoWeiter || 0, "Vom Zwischenstand zur nächsten Frage nach", [5, 10, 20, 30]),
    el("button", { type: "button", class: "klein", "aria-pressed": String(Boolean(a.pausiert)), onclick: () => tun("pausieren", { pausiert: !a.pausiert }) }, a.pausiert ? "Fortsetzen" : "Pausieren"),
    el("h2", {}, "Effekte"),
    el("div", { class: "aktionen" }, knopf("toene", a.toene, "Töne"), knopf("bilder", a.effekte, "Bildeffekte")),
    el("p", { class: "leise" }, "Die Töne kommen aus dem Gerät mit der Beamer-Ansicht. Steht dort „Töne einschalten“, einmal darauf klicken."));
}

// Klassen des Kontos aus der Schulapp-Zentrale. Die gewählte kommt ohne Code herein.
function klassenwahl(a) {
  if (!a.klassen) return false;
  const eine = a.klassen.length === 1;
  return el("div", { class: "klassenwahl" },
    el("h2", { id: "klassenfrage" }, eine ? "Ohne Code über die Schulapp-Zentrale" : "Welche Klasse spielt?"),
    el("div", { class: "aktionen", role: "group", "aria-labelledby": "klassenfrage" }, a.klassen.map((k) => {
      const an = k.id === a.klasseID;
      return el("button", { "aria-pressed": String(an), onclick: () => tun("klasse", { id: an ? "" : k.id }) }, (an ? "✓ " : "") + k.name);
    })),
    el("p", { class: "leise" }, a.klasse ? "Klasse " + a.klasse + " öffnet das Klassenquiz in der Schulapp-Zentrale und ist ohne Code dabei."
      : "Die gewählte Klasse kommt über die Schulapp-Zentrale ohne Code hinein. Ohne Auswahl gilt für alle der Code."));
}

// Die Lösung erscheint erst auf Knopfdruck und nur für diese Frage, denn manchmal zeigt der Beamer den Bildschirm der Lehrkraft.
let zeigeVorab = false;
function loesungVorab(a) {
  if (!a.vorab) return false;
  return el("div", { class: "vorab" },
    el("button", { class: "klein", "aria-pressed": String(zeigeVorab), onclick: () => { zeigeVorab = !zeigeVorab; zeichnen(); } }, zeigeVorab ? "Lösung verbergen" : "Lösung nur hier zeigen"),
    zeigeVorab && el("strong", { class: "haken" }, "✓ " + a.vorab));
}

// Name und Code kennt die ganze Klasse. Darum entscheidet die Lehrkraft, wer mit alten Punkten zurückkommt.
function rueckkehrer(a) {
  return (a.rueckkehr || []).map((r) => el("section", { class: "rueckkehr", role: "status" },
    el("div", {}, el("strong", {}, r.name + " möchte wieder mitspielen"),
      el("p", {}, r.verbunden ? "Achtung: " + r.name + " ist gerade noch auf einem anderen Gerät dabei. Es wird dann abgemeldet." : "Punkte und Antworten bleiben erhalten.")),
    el("div", { class: "aktionen" },
      el("button", { "aria-label": r.name + " ablehnen", onclick: () => tun("rueckkehr", { nr: r.nr, ja: false }) }, "Ablehnen"),
      el("button", { class: "haupt", "aria-label": r.name + " hereinlassen", onclick: () => tun("rueckkehr", { nr: r.nr, ja: true }) }, "Hereinlassen"))));
}

// ---------- Rechte Spalte: Wer ist dabei, wer fehlt noch? ----------

function entfernen(t, klasse, text) {
  const an = sicher === "weg" + t.id;
  return el("button", { class: an ? "sicher " + klasse : klasse, "aria-label": an ? null : t.name + (t.verbunden ? "" : ", nicht verbunden,") + " entfernen", onclick: () => {
    if (an) { sicher = ""; return tun("entfernen", { id: t.id }); }
    sicher = "weg" + t.id; zeichnen();
  } }, an ? t.name + " wirklich entfernen?" : text);
}

function teilnehmerliste(a) {
  const alle = a.teilnehmer || [];
  const leute = (liste, klasse, davor) => el("ul", { class: "leute" }, liste.map((t) =>
    el("li", {}, entfernen(t, klasse + (t.verbunden ? "" : " weg-da"), davor + t.name))));
  const hinweis = alle.length > 0 && el("p", { class: "leise" }, "Tippe auf einen Namen, um ihn zu entfernen." + (alle.some((t) => !t.verbunden) ? " Kursiv: gerade nicht verbunden." : ""));
  if (a.phase === "frage") {
    const offen = alle.filter((t) => !t.geantwortet), fertig = alle.filter((t) => t.geantwortet);
    return [el("p", { class: "anteil" }, el("strong", {}, a.geantwortet), "von " + a.anzahl + " haben geantwortet"),
      offen.length > 0 && [el("h2", {}, "Es fehlen noch"), leute(offen, "fehlt", "")],
      fertig.length > 0 && [el("h2", {}, "Fertig"), leute(fertig, "", "✓ ")], hinweis].flat();
  }
  const ueberschrift = el("h2", {}, mehrzahl(a.anzahl, "Teilnehmer", "Teilnehmer"));
  if (!alle.some((t) => t.eingabe)) return [ueberschrift, leute(alle, "", ""), hinweis];
  return [ueberschrift, el("ul", { class: "liste schmal" }, alle.map((t) => el("li", {},
    el("span", {}, t.name, !t.verbunden && el("span", { class: "leise" }, " · nicht verbunden")),
    el("span", { class: "rechts" }, t.eingabe ? el("span", { class: t.warRichtig ? "haken" : "" }, (t.warRichtig ? "✓ " : "") + t.eingabe)
      : el("span", { class: "leise" }, "keine Antwort"),
      t.eingabe && !t.warRichtig && a.frage.typ === "text" && el("button", {
        class: "klein", "aria-label": "Antwort von " + t.name + " gelten lassen",
        onclick: () => tun("gelten", { id: t.id, stand: a.stand }),
      }, "Gelten lassen")))))];
}
