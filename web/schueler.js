"use strict";
let ansicht = null;
let auswahl = [];      // noch nicht abgeschickte Auswahl bei mehreren richtigen Antworten
let auswahlFrage = "";
let ohneBild = "";     // letzte Ansicht ohne den Stand beim Aufdecken
let entwurf = "";      // getippte, noch nicht abgeschickte Antwort

let live, anmeldefehler = "";
let gewartet = ""; // Name, mit dem dieses Gerät zurück ins Quiz möchte
if (demo) live = verbinden(demoLive("schueler"), empfangen);
else ausDerZentrale().then((f) => { anmeldefehler = f; live = verbinden("/api/schueler/live", empfangen); });

// Die Lösung kommt hier so spät wie auf dem Beamer, sonst wäre die Spannung vorne weg.
function empfangen(a) {
  const v = ansicht;
  const kennung = [a.phase, a.frage && a.frage.nr].join();
  if (nochGespannt(kennung, a)) return;
  const mit = a.effekte && !a.ueben && v && !v.ueben;
  if (mit && a.phase === "aufloesung" && v.phase === "frage" && v.frage.nr === a.frage.nr) {
    spannen(kennung, a, LOESUNG_NACH, (neu) => {
      szeneSpielen("loesung", 1000);
      ansichtNeu(neu);
      if (neu.warRichtig) konfetti(60, [[0.5, 0.35, 0]]);
    });
    ansicht = { ...a, phase: "spannung" };
    return zeichnen();
  }
  ansichtNeu(a);
  if (mit && a.phase === "ende" && v.phase === "siegerehrung" && a.ich && a.ich.punkte && a.ich.platz <= 3) konfetti(120, [[0, 0.9, 1], [1, 0.9, -1]]);
}

function ansichtNeu(a) {
  // Neue Frage: alte Auswahl vergessen
  const kennung = a.frage ? a.phase + a.frage.nr + a.frage.text : "";
  const neu = kennung !== auswahlFrage;
  if (neu) { auswahl = a.frage && zumOrdnen(a.frage) ? ordnenVomServer(a.frage, a.wahl) : (a.wahl || []).slice(); entwurf = a.eingabe || ""; auswahlFrage = kennung; aktivesPaar = 0; }
  // Nur ein Teil mehr vom Bild: nicht neu zeichnen, sonst schließt sich beim Tippen die Tastatur
  const rest = JSON.stringify(a, (k, v) => (["bild", "aufgedeckt", "angehalten"].includes(k) ? undefined : v));
  const nurBild = !neu && rest === ohneBild && a.frage;
  ohneBild = rest;
  if (nurBild) { ansicht = a; bildZurFrage(a.frage); return; }
  ansicht = a;
  zeichnen();
  const feld = document.getElementById("eingabe");
  if (neu && feld && !demo) feld.focus(); // in der Demo bleibt der Fokus auf ihren Knöpfen
  if (neu && a.ueben) {
    window.scrollTo(0, 0);
    const weiter = document.getElementById("weiter");
    if (weiter) weiter.focus({ preventScroll: true });
  }
}

function zeichnen(fehler) {
  const a = ansicht;
  switch (a.phase) {
    case "beitreten": return beitreten();
    case "warten":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Du bist dabei!"),
        el("p", {}, "Gleich geht es los. Schau nach vorne."),
        a.tempoMax && el("p", { class: "leise" }, tempoHinweis(a)),
        a.zentrale && werAnders(a)));
    case "frage": return frage(a, fehler);
    case "spannung":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Und richtig ist …"), el("p", {}, "Schau nach vorne!")));
    case "aufloesung": return aufloesung(a, fehler);
    case "uebungsende": return uebungsende(a, fehler);
    case "zwischenstand":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Zwischenstand"), meinPlatz(a.ich)));
    case "siegerehrung":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Siegerehrung"), el("p", {}, "Schau nach vorne!")));
    case "ende":
      return zeigen(kopf(a), el("section", { class: "mitte" },
        el("h1", {}, "Geschafft!"), meinPlatz(a.ich),
        el("p", {}, a.ich.richtig + " von " + a.fragen + " richtig"),
        uebenAnbieten(a, fehler)));
  }
}

function kopf(a) {
  return el("header", { class: "kopf" }, el("span", {}, a.frage ? zaehler(a) : a.titel), el("strong", { class: "schub" }, a.name), modusKnopf(),
    a.ueben && a.frage && el("button", { class: "klein", onclick: uebe("schluss") }, "Üben beenden"));
}

function beitreten() {
  // Nur der Hinweis hat sich geändert: Schon Getipptes bleibt stehen
  const a = ansicht;
  const stand = [a.weg, a.name, a.klasse, a.fehler].join("|");
  const schonDa = document.getElementById("einreichen");
  if (schonDa && schonDa.dataset.stand === stand) { schonDa.hidden = !ansicht.einreichen; return; }
  const einreichlink = el("p", { id: "einreichen", "data-stand": stand, class: "zentriert", hidden: !a.einreichen },
    el("a", { class: "knopf", href: "/schueler/frage" }, "Eigene Frage einreichen"));
  const leiste = el("header", { class: "kopf" }, el("span", { class: "name" }, "Klassenquiz"), el("span", { class: "schub" }), modusKnopf());
  if (a.weg === "rueckkehr") {
    gewartet = a.name;
    return zeigen(leiste, el("section", { class: "mitte" },
      el("h1", {}, "Hallo " + a.name + "!"),
      el("p", {}, "Sag deiner Lehrkraft Bescheid. Sie lässt dich mit deinen Punkten wieder herein."),
      el("p", {}, el("button", { type: "button", class: "klein", onclick: async () => {
        gewartet = "";
        try { await senden("/api/schueler/zurueckziehen"); } catch (f) { zeichnen(); }
      } }, "Doch einen anderen Namen nehmen"))), einreichlink);
  }
  if (a.weg === "warten") {
    return zeigen(leiste, el("section", { class: "mitte" },
      el("h1", {}, a.name ? "Hallo " + a.name + "!" : "Hallo Klasse " + a.klasse + "!"),
      a.fehler ? el("p", { class: "fehler", role: "alert" }, a.fehler)
        : el("p", {}, a.name ? "Sobald deine Lehrkraft ein Quiz startet, bist du dabei." : "Sobald deine Lehrkraft ein Quiz startet, geht es hier weiter."),
      a.name && werAnders(a)), einreichlink);
  }
  const mitCode = a.weg !== "name", mitName = a.weg !== "code";
  const code = new URLSearchParams(location.search).get("code") || "";
  const meldung = el("p", { class: "fehler", role: "alert" }, gewartet ? "Als " + gewartet + " geht es gerade nicht. Frag deine Lehrkraft oder nimm einen anderen Namen." : anmeldefehler);
  gewartet = "";
  const beitritt = async (zurueck) => {
    knopf.disabled = warSchonDa.disabled = true;
    meldung.textContent = "";
    try {
      await senden("/api/schueler/beitreten", { code: feldCode.value, name: feldName.value, zurueck });
      live.neu(); // jetzt mit der Kennung aus dem Keks
    } catch (f) {
      meldung.textContent = f.message;
      warSchonDa.hidden = !f.vergeben;
      knopf.disabled = warSchonDa.disabled = false;
    }
  };
  const warSchonDa = el("button", { type: "button", hidden: true, onclick: () => beitritt(true) }, "Das bin ich, ich war schon dabei");
  const feldCode = el("input", { id: "code", inputmode: "numeric", autocomplete: "off", maxlength: 6, required: mitCode, value: code });
  const feldName = el("input", { id: "name", autocomplete: "off", autocapitalize: "words", spellcheck: "false", maxlength: 20, required: mitName });
  const knopf = el("button", { class: "haupt" }, "Mitmachen");
  zeigen(leiste, el("form", {
    class: "karte", onsubmit: (e) => { e.preventDefault(); beitritt(false); },
  },
    el("h1", {}, mitName ? "Mitmachen beim Quiz" : "Hallo " + a.name + "!"),
    mitCode && [el("label", { for: "code" }, "Code vom Beamer"), feldCode],
    mitName && [el("label", { for: "name" }, "Dein Spitzname"), feldName],
    meldung, warSchonDa, knopf, !mitName && werAnders(a)), einreichlink);
  (mitName && (code || !mitCode) ? feldName : feldCode).focus();
}

// Geteiltes iPad: Hier sitzt vielleicht ein anderes Kind als das angemeldete
function werAnders(a) {
  return el("p", {}, el("button", { type: "button", class: "klein", onclick: async () => {
    try { await senden("/api/schueler/abmelden"); live.neu(); } catch (f) { zeichnen(); }
  } }, "Nicht " + a.name + "? Abmelden"));
}

function fragenkopf(a) {
  const f = a.frage;
  return el("div", { class: "frageanfang" },
    !a.ueben && fortschritt(f.nr, f.von),
    el("div", { class: "mit-uhr" }, el("h1", { class: "frage" }, f.text), uhr(f)));
}

// Der letzte Schritt: gelb, solange etwas nicht abgeschickt ist, grün, sobald es angekommen ist
function abschickleiste(knopf) {
  const text = el("p", { class: "status", role: "status" });
  const leiste = el("div", { class: "abschicken" }, text, knopf);
  leiste.stand = (art, satz, fehler) => {
    leiste.className = "abschicken " + art;
    text.className = fehler ? "fehler" : "status";
    text.setAttribute("role", fehler ? "alert" : "status");
    text.replaceChildren(...(fehler ? [fehler] : art === "offen" ? [el("strong", {}, "Noch nicht abgeschickt!"), " " + satz]
      : art === "da" ? [el("strong", {}, "✓ Antwort ist angekommen."), " " + satz] : [satz]));
    knopf.disabled = art !== "offen";
    knopf.hidden = art === "da";
  };
  return leiste;
}

function tippen(a, fehler) {
  const f = a.frage;
  const gesendet = a.eingabe || "";
  const schaetzen = f.typ === "schaetzen";
  const knopf = el("button", { class: "haupt" }, gesendet ? "Änderung abschicken" : "Antwort abschicken");
  const leiste = abschickleiste(knopf);
  const pruefen = (meldung) => {
    const jetzt = entwurf.trim();
    if (jetzt && jetzt !== gesendet) leiste.stand("offen", gesendet ? "Schick deine Änderung ab." : "Fertig? Dann schick es ab.", meldung);
    else if (gesendet && jetzt) leiste.stand("da", "Du kannst sie noch ändern." + letzteZaehlt(a), meldung);
    else leiste.stand("", gesendet ? "Es zählt noch: " + gesendet + (f.einheit ? " " + f.einheit : "") : aufgabe(f), meldung);
  };
  const feld = el("input", {
    id: "eingabe", autocomplete: "off", autocapitalize: "off", autocorrect: "off", spellcheck: "false",
    inputmode: schaetzen ? "decimal" : "text", maxlength: schaetzen ? 20 : 80, value: entwurf,
    "aria-label": schaetzen ? "Deine Schätzung" : "Deine Antwort",
    oninput: () => { entwurf = feld.value; pruefen(); },
  });
  pruefen(fehler);
  zeigen(kopf(a),
    el("section", { class: "frageseite" }, fragenkopf(a), bildZurFrage(f), tonZurFrage(f),
    el("form", { class: "tippen", onsubmit: (e) => { e.preventDefault(); if (!knopf.disabled) abschicken(f.nr, [], entwurf); } },
      el("div", { class: "eingabe" }, feld, f.einheit && el("span", {}, f.einheit)), leiste)));
}

function ordnen(a, fehler) {
  const f = a.frage;
  const gesendet = a.wahl || [];
  const fertig = ordnenFertig(f, auswahl);
  const angekommen = gesendet.length > 0 && gesendet.join() === ordnenWahl(f, auswahl).join();
  const leiste = abschickleiste(el("button", { class: "haupt", onclick: () => abschicken(f.nr, ordnenWahl(f, auswahl)) }, gesendet.length ? "Änderung abschicken" : "Antwort abschicken"));
  if (angekommen) leiste.stand("da", "Du kannst sie noch ändern: Tippe an, was nicht passt." + letzteZaehlt(a), fehler);
  else if (fertig) leiste.stand("offen", gesendet.length ? "Schick deine Änderung ab." : "Passt alles? Dann schick es ab.", fehler);
  else leiste.stand("", gesendet.length ? "Deine Änderung ist noch nicht abgeschickt." : aufgabe(f), fehler);
  zeigen(kopf(a),
    el("section", { class: "frageseite" }, fragenkopf(a), bildZurFrage(f), tonZurFrage(f),
    ordnenAntwort(f, auswahl, () => zeichnen()),
    leiste));
}

function frage(a, fehler) {
  const f = a.frage;
  if (zumOrdnen(f)) return ordnen(a, fehler);
  if (zumTippen(f)) return tippen(a, fehler);
  const gesendet = a.wahl || [];
  const mehrere = f.mehrere;
  const gewaehlt = mehrere ? auswahl : gesendet;
  const unveraendert = gesendet.length > 0 && gesendet.join() === auswahl.slice().sort().join();
  const knoepfe = f.antworten.map((text, i) => el("button", {
    type: "button",
    class: "antwort farbe" + i + (gewaehlt.includes(i) ? " gewaehlt" : ""),
    "aria-pressed": String(gewaehlt.includes(i)),
    onclick: () => {
      if (!mehrere) return abschicken(f.nr, [i]);
      auswahl = auswahl.includes(i) ? auswahl.filter((x) => x !== i) : auswahl.concat(i);
      zeichnen();
    },
  }, el("span", { class: "marke" }, buchstabe(i)), el("span", { class: "text" }, text,
    gesendet.includes(i) && gewaehlt.includes(i) && el("span", { class: "darunter" }, "✓ gewählt"))));
  const leiste = mehrere && abschickleiste(el("button", { class: "haupt", onclick: () => abschicken(f.nr, auswahl) }, gesendet.length ? "Änderung abschicken" : "Antwort abschicken"));
  if (mehrere) {
    if (unveraendert) leiste.stand("da", "Du kannst sie noch ändern." + letzteZaehlt(a), fehler);
    else if (auswahl.length) leiste.stand("offen", gesendet.length ? "Schick deine Änderung ab." : "Alle richtigen gewählt? Dann schick es ab.", fehler);
    else leiste.stand("", gesendet.length ? "Nichts gewählt. Es zählt noch deine abgeschickte Antwort." : "Hier sind mehrere Antworten richtig.", fehler);
  }
  let status = "Tippe auf deine Antwort.";
  if (gesendet.length) status = "Antwort ist angekommen. Du kannst sie noch ändern." + letzteZaehlt(a);
  zeigen(kopf(a),
    el("section", { class: "frageseite" }, fragenkopf(a), bildZurFrage(f), tonZurFrage(f),
    el("div", { class: "antworten n" + f.antworten.length }, knoepfe),
    leiste || (fehler ? el("p", { class: "fehler", role: "alert" }, fehler) : el("p", { class: "status", role: "status" }, status))));
}

// Für das Tempo zählt die Zeit bis zur letzten Änderung. Bei „am nächsten dran“ zählt Tempo nicht.
const letzteZaehlt = (a) => (a.tempoMax && !a.frage.amNaechsten ? " Für das Tempo zählt die letzte Änderung." : "");

// Ist die Zeit um, geht auch das noch ab, was gewählt oder getippt, aber nicht abgeschickt ist.
zeitUm = () => {
  if (!ansicht || ansicht.phase !== "frage") return;
  const f = ansicht.frage;
  if (zumOrdnen(f)) {
    const wahl = ordnenWahl(f, auswahl); // auch angefangen: Jede richtige Stelle zählt
    if (wahl.some((w) => w >= 0) && wahl.join() !== (ansicht.wahl || []).join()) abschicken(f.nr, wahl);
  } else if (zumTippen(f)) {
    if (entwurf.trim() && entwurf.trim() !== (ansicht.eingabe || "")) abschicken(f.nr, [], entwurf);
  } else if (f.mehrere && auswahl.length && auswahl.slice().sort().join() !== (ansicht.wahl || []).join()) {
    abschicken(f.nr, auswahl);
  }
};

async function abschicken(nr, wahl, text) {
  try {
    await senden(demo ? "/api/lehrkraft/demo/antwort" : "/api/schueler/antwort", { demo: demo || undefined, frage: nr, wahl, text });
  } catch (f) {
    if (ansicht.phase === "frage") zeichnen(f.message);
  }
}

function aufloesung(a, fehler) {
  const f = a.frage, meine = a.wahl || [];
  const dabei = meine.length || a.eingabe;
  // Mehrere richtige: Alles Gewählte stimmt, aber es fehlt noch etwas. Punkte gibt es dafür nicht.
  const unvollstaendig = f.mehrere && dabei && !a.warRichtig && meine.every((i) => f.richtig.includes(i));
  const titel = !dabei ? "Keine Antwort abgegeben"
    : f.amNaechsten ? (a.warRichtig ? "Am nächsten dran!" : a.plus ? "Nah dran!" : "Andere waren näher dran")
    : a.warRichtig ? "Richtig!"
    : zumOrdnen(f) && ordnenStellen(f, meine) ? "Teilweise richtig: " + ordnenStellen(f, meine) + " von " + f.folge.length
    : unvollstaendig ? "Noch nicht vollständig: " + meine.length + " von " + f.richtig.length + " gefunden"
    : "Leider falsch";
  zeigen(kopf(a), el("section", { class: "frageseite" },
    el("div", { class: "urteil " + (a.warRichtig || a.plus || zumOrdnen(f) && ordnenStellen(f, meine) ? "gut" : unvollstaendig ? "halb" : "schlecht"), role: "status" }, titel,
      a.plus && el("div", { class: "plus" }, "+" + mehrzahl(a.plus, "Punkt", "Punkte")),
      a.plusTempo && el("div", { class: "davon" }, "davon " + a.plusTempo + " für dein Tempo")),
    el("h1", { class: "frage" }, f.text), bildZurFrage(f), tonZurFrage(f),
    zumOrdnen(f) ? ordnenAufloesung(f, meine)
    : zumTippen(f) ? el("div", {}, loesung(f), a.eingabe && el("p", {}, "Deine Antwort: ", el("strong", {}, a.eingabe + (f.einheit ? " " + f.einheit : ""))))
    : el("ol", { class: "antworten n" + f.antworten.length }, f.antworten.map((text, i) => {
      const richtig = f.richtig.includes(i);
      return el("li", { class: "antwort farbe" + i + (richtig ? " richtig" : " falsch") },
        el("span", { class: "marke" }, buchstabe(i)), el("span", { class: "text" }, text,
          (richtig || meine.includes(i)) && el("span", { class: "darunter" }, richtig && el("span", { class: "haken" }, "✓ richtig"),
            richtig && meine.includes(i) && " · ", meine.includes(i) && "deine Antwort",
            richtig && dabei && f.mehrere && !meine.includes(i) && " · fehlt bei dir")));
    })),
    erklaerung(f), uebenWeiter(a, fehler)));
}
