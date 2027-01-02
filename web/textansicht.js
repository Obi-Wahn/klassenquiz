"use strict";
// Das ganze Quiz als Text schreiben, einfügen oder kopieren. Der Server rechnet zwischen Text und Feldern um,
// gespeichert wird erst mit „Speichern“. quiz, merken(), melden(), aufbauen() und frageFehler() stehen in editor.js.

let textmodus = false;
const textbox = el("textarea", { id: "quiztext", rows: 24, spellcheck: "true", placeholder: "Titel: Mein Quiz\n\nFrage: Wie heißt die Hauptstadt von Frankreich?\n+ Paris\n- Lyon", oninput: () => { merken(); bald(); } });
const pruefergebnis = el("section", { class: "pruefung", role: "status", "aria-label": "Erkannte Fragen" });

const muster = {
  auswahl: "Frage: Wie heißt die Hauptstadt von Frankreich?\n+ Paris\n- Lyon\n- Marseille\n- Nizza",
  "wahr-falsch": "Frage: Frankreich grenzt an Spanien.\nWahr",
  schaetzen: "Frage: Wie hoch ist der Eiffelturm?\nSchätzen: 330 m",
  text: "Frage: Wie heißt der Fluss in Paris?\nLösung: Seine\nLösung: die Seine",
  reihenfolge: "Frage: Sortiere nach der Zeit, das Älteste zuerst.\n1. Karl der Große\n2. Ludwig XIV.\n3. Napoleon",
  zeitstrahl: "Frage: Ordne die Ereignisse auf dem Zeitstrahl.\nZeitstrahl: mit Jahreszahlen\n1. 1492 = Kolumbus erreicht Amerika\n2. 1517 = Luther veröffentlicht seine Thesen\n3. 1789 = Französische Revolution",
  zuordnen: "Frage: Was gehört zusammen?\nFrankreich = Paris\nItalien = Rom\nSpanien = Madrid",
  bild: "Frage: Welches Bauwerk ist das?\nBild: turm.jpg\nLösung: Eiffelturm",
  ton: "Frage: Welches Lied ist das?\nTon: lied.mp3\n+ Marseillaise\n- Ode an die Freude",
  puzzle: "Frage: Was ist zu sehen?\nBild: schloss.jpg\nAufdecken: 5\nLösung: Schloss Versailles",
};

async function umrechnen(pfad, daten) {
  const antwort = await fetch("/api/lehrkraft/" + pfad, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(daten) })
    .catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm."); });
  const inhalt = await antwort.json().catch(() => ({}));
  if (antwort.status === 401) throw neuAnmelden();
  if (!antwort.ok) {
    const f = new Error(inhalt.fehler || "Das hat nicht geklappt.");
    f.frage = inhalt.frage;
    throw f;
  }
  return inhalt;
}

const fuerServer = (fragen) => ({ datei: quiz.datei, stand: quiz.stand, titel: quiz.titel, fach: quiz.fach, klasse: quiz.klasse,
  zeit: quiz.zeit, ohneTempo: quiz.ohneTempo, notizen: quiz.notizen, fragen: fragen.map(zumServer) });

async function zumText() {
  const fragen = quiz.fragen.slice();
  try {
    const { text } = await umrechnen("als-text", fuerServer(fragen));
    textOeffnen(text);
  } catch (e) {
    if (e.frage !== undefined) return frageFehler(fragen[e.frage], e.message);
    melden(e.knoten || e.message, true);
  }
}

function textOeffnen(text) {
  textmodus = true;
  textbox.value = text;
  aufbauen();
  kiZeichnen();
  pruefen();
  textbox.focus();
  textbox.setSelectionRange(0, 0);
  textbox.scrollTop = 0;
}

// Übernimmt den Text in quiz. Datei und Stand bleiben, sonst überschreibt das Speichern nichts mehr.
async function textUebernehmen() {
  const { quiz: neu } = await umrechnen("aus-text", { text: textbox.value });
  quiz = { ...neu, datei: quiz.datei, stand: quiz.stand, notizen: neu.notizen || [], fragen: neu.fragen.map(vomServer) };
}

async function zuDenFeldern() {
  try {
    await textUebernehmen();
  } catch (e) { return melden(e.knoten || e.message, true); }
  textmodus = false;
  fehlerFrage = null;
  aktiv = quiz.fragen[0] || "quiz";
  aufbauen();
  if (geaendert) melden("Noch nicht gespeichert.");
}

// ---------- Prüfen beim Tippen ----------

let wartet = 0, pruefung = 0;
function bald() { clearTimeout(wartet); wartet = setTimeout(pruefen, 500); }

async function pruefen() {
  const nr = ++pruefung;
  let inhalt;
  try {
    inhalt = await umrechnen("aus-text", { text: textbox.value });
  } catch (e) {
    if (nr !== pruefung) return;
    const zeile = Number((e.message.match(/^Zeile (\d+):/) || [])[1]);
    return pruefergebnis.replaceChildren(el("p", { class: "fehler" }, e.knoten || e.message.replace(/[.!]?$/, ".")),
      ...(zeile ? [el("button", { type: "button", class: "klein", onclick: () => zurZeile(zeile) }, "Zu Zeile " + zeile)] : []));
  }
  if (nr !== pruefung) return;
  const { fragen } = inhalt.quiz;
  Object.assign(quiz, { titel: inhalt.quiz.titel, fach: inhalt.quiz.fach, klasse: inhalt.quiz.klasse }); // für die Leiste oben
  listeZeichnen();
  pruefergebnis.replaceChildren(
    fragen.length ? el("p", { class: "haken" }, "✓ " + mehrzahl(fragen.length, "Frage", "Fragen") + " erkannt")
      : el("p", { class: "leise" }, "Hier erscheinen die erkannten Fragen."),
    el("ol", {}, fragen.map((f) => el("li", {}, f.text,
      el("span", { class: "leise" }, arten[artVon(f)] + ": " + loesungKurz(f))))),
    ...inhalt.hinweise.map((h) => el("p", { class: "leise" }, h + " In der Ansicht „Einzeln“ kannst du die Datei auswählen.")));
}

function zurZeile(nr) {
  const zeilen = textbox.value.split("\n");
  const anfang = zeilen.slice(0, nr - 1).join("\n").length + (nr > 1 ? 1 : 0);
  textbox.focus();
  textbox.setSelectionRange(anfang, anfang + (zeilen[nr - 1] || "").length);
  textbox.scrollTop = textbox.scrollHeight * (nr - 1) / zeilen.length - textbox.clientHeight / 3;
}

// ---------- Muster, Kopieren, Herunterladen ----------

function einfuegen(art) {
  const bisher = textbox.value.trimEnd();
  const vorn = bisher ? bisher + "\n\n" : "";
  textbox.value = vorn + muster[art] + "\n";
  merken(); pruefen();
  textbox.focus();
  textbox.setSelectionRange(vorn.length + "Frage: ".length, vorn.length + muster[art].indexOf("\n"));
  textbox.scrollTop = textbox.scrollHeight;
}

function textKopieren() {
  textbox.focus();
  textbox.select();
  melden(document.execCommand("copy") ? "✓ Text kopiert" : "Der Text ist markiert. Bitte mit Strg+C oder ⌘C kopieren.");
}

function textLaden() {
  const adresse = URL.createObjectURL(new Blob([textbox.value], { type: "text/plain;charset=utf-8" }));
  const link = el("a", { href: adresse, download: quiz.datei || "quiz.txt" });
  document.body.append(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(adresse), 10000);
}

function textansicht() {
  const regel = (zeichen, text) => [el("dt", {}, zeichen), el("dd", {}, text)];
  const wahl = el("select", { "aria-label": "Muster anhängen", onchange: () => { const art = wahl.value; wahl.value = ""; if (art) einfuegen(art); } },
    el("option", { value: "" }, "Muster anhängen …"), Object.entries(arten).map(([art, name]) => el("option", { value: art }, name)));
  return [
    el("section", { class: "haupt-teil" },
      el("div", { class: "titelzeile" }, umschalter(), wahl,
        el("button", { type: "button", id: "ki-knopf", "aria-expanded": String(kiOffen), onclick: kiUmschalten }, "KI-Vorlage"),
        el("button", { type: "button", onclick: textKopieren }, "Kopieren"),
        el("button", { type: "button", onclick: textLaden }, "Herunterladen")),
      kibereich,
      el("label", { class: "feld", for: "quiztext" }, "Eine Leerzeile trennt die Fragen. Text aus einem anderen Programm lässt sich hier einfügen."), textbox,
      el("p", { class: "leise" }, "Bilder und Töne stehen im Text nur mit Namen. Mit „Exportieren“ auf der Seite „Quizze“ sind sie dabei.")),
    el("aside", { class: "seite" }, pruefergebnis,
      el("details", { open: true }, el("summary", {}, "So schreibst du die Fragen"),
        el("dl", { class: "regeln" },
          regel("+ Paris", "richtige Antwort"), regel("- Lyon", "falsche Antwort"),
          regel("Wahr", "oder „Falsch“, wenn die Frage eine Aussage ist"),
          regel("Schätzen: 330 m ± 20", "Schätzfrage. Einheit und erlaubte Abweichung sind freiwillig"),
          regel("Lösung: Seine", "Antwort eintippen. Jede weitere Zeile „Lösung:“ gilt auch"),
          regel("1. Karl der Große", "Reihenfolge, die Nummern sind die Lösung"),
          regel("Zeitstrahl: mit Jahreszahlen", "darunter nummeriert „1. 1492 = Kolumbus erreicht Amerika“, das Älteste zuerst. Mit „Zeitstrahl: nur Ereignisse“ erscheinen Zeitangaben erst mit der Lösung"),
          regel("Italien = Rom", "Zuordnen, ein Paar je Zeile"),
          regel("Erklärung: …", "erscheint mit der Lösung, bei jeder Frage möglich"),
          regel("Zeit: 30", "Zeitlimit in Sekunden für diese Frage, vor der ersten Frage für das ganze Quiz"),
          regel("# Notiz", "sieht die Klasse nicht")),
        el("p", { class: "leise" }, "„Frage:“ darf fehlen, wenn eine Leerzeile davorsteht. Oben gehen „Titel:“, „Fach:“ und „Klasse:“."))),
  ];
}
