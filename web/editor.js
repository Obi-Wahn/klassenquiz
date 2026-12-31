"use strict";
// Der Editor hat eine eigene Seite: Die Live-Ansicht würde beim Neuzeichnen Eingaben überschreiben.

const adresse = new URLSearchParams(location.search);
let quiz = { datei: adresse.get("datei") || "", stand: "", titel: "", fach: adresse.get("fach") || "", klasse: adresse.get("klasse") || "", zeit: 0, ohneTempo: false, notizen: [], fragen: [] };
let geaendert = false;
let sicher = "";    // Knopf, der auf die Bestätigung wartet

// Links steht die Liste, rechts, was gerade gewählt ist: eine Frage, "quiz" (Titel und Einstellungen) oder "neu"
let aktiv = "quiz";
const liste = el("nav", { class: "seite", "aria-label": "Fragen im Quiz" });
const bereich = el("div", { class: "haupt-teil" });
const status = el("p", { role: "status" });
const quizname = el("span", { class: "name" });
const titel = el("input", { type: "text", id: "titel", maxlength: 100, oninput: () => { quiz.titel = titel.value; merken(); } });
const speicherknopf = el("button", { type: "button", class: "haupt", onclick: speichern }, "Speichern");

// Die Demo zeigt, was gespeichert ist. Mit offenen Änderungen wird darum vorher gespeichert.
const demoknopf = el("button", { type: "button", onclick: async () => {
  if (geaendert || !quiz.datei) await speichern();
  if (geaendert || !quiz.datei) return; // die Meldung dazu steht in der Leiste
  location.href = "/lehrkraft/demo?" + new URLSearchParams({ datei: quiz.datei, frage: Math.max(0, quiz.fragen.indexOf(aktiv)) + 1 });
} }, "Demo");
const demoText = () => { demoknopf.textContent = geaendert || !quiz.datei ? "Speichern und Demo" : "Demo"; };

const uploads = () => { speicherknopf.disabled = demoknopf.disabled = laeuft > 0; };

window.addEventListener("beforeunload", (e) => { if (geaendert) e.preventDefault(); });

function merken() {
  geaendert = true;
  demoText();
  if (sicher) { sicher = ""; zeichnen(); }
  if (!textmodus) listeZeichnen();
  melden("Noch nicht gespeichert.");
}

function melden(text, istFehler) {
  status.className = istFehler ? "fehler" : "leise";
  status.replaceChildren(...[].concat(text));
}

// ---------- Zeichnen ----------

function zeichnen(fokus) {
  if (typeof aktiv === "object" && !quiz.fragen.includes(aktiv)) aktiv = "quiz";
  listeZeichnen();
  bereich.replaceChildren(aktiv === "quiz" ? quizfelder() : aktiv === "neu" ? neueFrageWaehlen() : karte(aktiv, quiz.fragen.indexOf(aktiv)));
  if (fokus) (document.getElementById(fokus) || document.getElementById("titel") || speicherknopf).focus();
}

function oeffnen(ziel, fokus) {
  aktiv = ziel; sicher = "";
  zeichnen(fokus);
  if (bereich.getBoundingClientRect().top < 0 || matchMedia("(max-width: 55.99rem)").matches) bereich.scrollIntoView({ block: "start" });
}

const listenknopf = (ziel, nr, text, klein, falsch) => el("button", {
  type: "button", class: "listenknopf" + (falsch ? " falsch" : ""), "aria-current": String(aktiv === ziel),
  onclick: () => oeffnen(ziel, ziel === "quiz" ? "titel" : "f" + ziel.id + "text"),
}, nr && el("span", { class: "nr" }, nr), el("span", {}, el("span", { class: "text" }, text), el("span", { class: "leise" }, klein)));

function listeZeichnen() {
  quizname.replaceChildren(quiz.titel || "Neues Quiz", el("small", {}, [quiz.fach, quiz.klasse && "Klasse " + quiz.klasse].filter(Boolean).join(" · ")));
  const vorher = liste.querySelector(".fragenliste"), hoehe = vorher ? vorher.scrollTop : 0;
  const fragen = el("ol", { class: "fragenliste" }, quiz.fragen.map((f, i) =>
    el("li", {}, listenknopf(f, i + 1, f.text || "Noch ohne Text", arten[f.art], fehlerFrage === f))));
  liste.replaceChildren(umschalter(),
    listenknopf("quiz", "", "Titel und Einstellungen", "Fach, Klasse, Zeitlimit"), fragen,
    el("button", { type: "button", class: "breit", id: "dazu", onclick: () => oeffnen("neu", "art-auswahl") }, "＋ Frage hinzufügen"),
    el("button", { type: "button", class: "breit", id: "ausPool", onclick: () => { oeffnen("neu"); poolOeffnen(); } }, "＋ Aus dem Fragenpool"));
  fragen.scrollTop = hoehe;
}

const umschalter = () => el("div", { class: "umschalter", role: "group", "aria-label": "Ansicht" },
  el("button", { type: "button", "aria-pressed": String(!textmodus), onclick: () => textmodus && zuDenFeldern() }, "Einzeln"),
  el("button", { type: "button", "aria-pressed": String(textmodus), onclick: () => textmodus || zumText() }, "Als Text"));

function frageDazu(...neue) {
  quiz.fragen.push(...neue);
  aktiv = neue[0]; // vor merken(), das die Liste zeichnet
  merken();
  oeffnen(neue[0], "f" + neue[0].id + "text");
}

function neueFrageWaehlen() {
  poolbereich.replaceChildren();
  return el("section", {}, el("h1", {}, "Was für eine Frage soll es sein?"),
    el("div", { class: "arten" }, Object.entries(arten).map(([art, name]) => el("button", { type: "button", id: "art-" + art, onclick: () => frageDazu(neueFrage(art)) },
      name, el("span", { class: "leise" }, artHinweis[art])))),
    poolbereich);
}

const artHinweis = {
  auswahl: "Eine oder mehrere sind richtig", "wahr-falsch": "Eine Aussage beurteilen", schaetzen: "Eine Zahl schätzen",
  bild: "Eine Frage zu einem Bild", text: "Ein Wort oder einen Namen schreiben", reihenfolge: "In die richtige Folge bringen",
  zuordnen: "Passende Paare finden", ton: "Eine Frage zu einem Ton", puzzle: "Das Bild erscheint Stück für Stück",
};

function karte(f, nr) {
  const id = "f" + f.id;
  const schieben = (um, wort, zeichen) => el("button", {
    type: "button", class: "klein", id: id + wort, "aria-label": "Frage " + (nr + 1) + " nach " + wort, disabled: !quiz.fragen[nr + um],
    onclick: () => {
      quiz.fragen.splice(nr, 1); quiz.fragen.splice(nr + um, 0, f);
      merken(); zeichnen(id + (quiz.fragen[nr + 2 * um] ? wort : "text"));
    },
  }, zeichen);
  const weg = sicher === id;
  return el("section", { id, "aria-label": "Frage " + (nr + 1) },
    el("div", { class: "titelzeile" }, el("h1", {}, "Frage " + (nr + 1)),
      schieben(-1, "oben", "↑ Nach oben"), schieben(1, "unten", "↓ Nach unten"),
      el("button", {
        type: "button", class: "klein" + (weg ? " sicher" : ""), id: id + "weg", "aria-label": weg ? null : "Frage " + (nr + 1) + " löschen", onclick: () => {
          if (!weg) { sicher = id; return zeichnen(id + "weg"); }
          sicher = ""; quiz.fragen.splice(nr, 1);
          aktiv = quiz.fragen[nr] || quiz.fragen[nr - 1] || "quiz";
          merken();
          zeichnen(aktiv === "quiz" ? "titel" : "f" + aktiv.id + "text");
        },
      }, weg ? "Wirklich löschen?" : "Löschen")),
    fehlerFrage === f && el("p", { class: "fehler", role: "alert" }, f.fehler),
    el("div", { class: "zahlen gleich" },
      el("div", {}, el("label", { class: "feld", for: id + "art" }, "Art der Frage"), artwahl(f, id, null)),
      el("div", {}, el("label", { class: "feld", for: id + "zeit" }, "Zeitlimit"),
        zeitwahl(id + "zeit", f.zeit, [[0, quiz.zeit ? "wie im Quiz (" + quiz.zeit + " Sekunden)" : "wie im Quiz (ohne)"], [-1, "ohne"]], (n) => { f.zeit = n; merken(); }))),
    fragenfelder(f, id));
}

// Auswahl für ein Zeitlimit. Von Hand eingetragene Zeiten bleiben wählbar.
function zeitwahl(id, wert, besondere, beiWahl) {
  const zeiten = [10, 15, 20, 30, 45, 60, 90, 120, 180, 300];
  if (wert > 0 && !zeiten.includes(wert)) zeiten.push(wert);
  const feld = el("select", { id, onchange: () => beiWahl(Number(feld.value)) },
    besondere.concat(zeiten.sort((a, b) => a - b).map((n) => [n, n + " Sekunden"]))
      .map(([n, text]) => el("option", { value: n, selected: n === wert }, text)));
  return feld;
}

function spielregeln() {
  const tempo = el("input", { type: "checkbox", checked: !quiz.ohneTempo, onchange: () => { quiz.ohneTempo = !tempo.checked; merken(); } });
  return el("section", { class: "karte" },
    el("div", { class: "zeitfeld" }, el("label", { for: "zeit" }, "Zeitlimit für alle Fragen"),
      zeitwahl("zeit", quiz.zeit, [[0, "ohne"]], (n) => { quiz.zeit = n; merken(); zeichnen("zeit"); })),
    el("p", { class: "leise" }, "Ist die Zeit um, löst das Quiz von selbst auf. Bei jeder Frage lässt sich etwas anderes einstellen."),
    el("label", { class: "wahl" }, tempo, "Schnelle richtige Antworten bekommen bis zu 5 Punkte extra"));
}

// ---------- Aus dem Fragenpool ----------

const poolbereich = el("div", {});

async function poolOeffnen() {
  let pool;
  try {
    const inhalt = await holen("/api/lehrkraft/fragen");
    pool = inhalt.pool;
    if (!pool.length) throw new Error(inhalt.fehler || "Der Fragenpool ist noch leer. Er füllt sich mit den Fragen, die du unter „Fragen der Klasse“ aufnimmst.");
  } catch (e) { return poolbereich.replaceChildren(el("p", { class: "fehler", role: "alert" }, e.knoten || e.message)); }
  const gewaehlt = new Set();
  const zu = () => { poolbereich.replaceChildren(); document.getElementById("ausPool").focus(); };
  const dazu = el("button", { type: "button", class: "haupt", disabled: true, onclick: () => {
    frageDazu(...pool.filter((p) => gewaehlt.has(p.id)).map((p) => vomServer(p.frage)));
  } }, "Übernehmen");
  poolbereich.replaceChildren(el("section", { class: "karte", "aria-label": "Fragenpool" },
    poolliste(pool, gewaehlt, () => {
      dazu.disabled = !gewaehlt.size;
      dazu.textContent = gewaehlt.size ? mehrzahl(gewaehlt.size, "Frage", "Fragen") + " übernehmen" : "Übernehmen";
    }),
    el("div", { class: "aktionen" }, dazu, el("button", { type: "button", onclick: zu }, "Abbrechen"))));
  poolbereich.scrollIntoView({ block: "nearest" });
}

// ---------- Laden, Speichern, Löschen ----------

async function speichern() {
  speicherknopf.disabled = true;
  geaendert = false; // Was ab jetzt getippt wird, zählt wieder als Änderung
  if (textmodus) {
    try {
      await textUebernehmen();
    } catch (e) {
      geaendert = true;
      speicherknopf.disabled = laeuft > 0;
      return melden(["Noch nicht gespeichert. "].concat(e.knoten || e.message), true);
    }
  }
  const falsch = quiz.fragen.find(dateiFehlt);
  if (falsch) {
    geaendert = true;
    speicherknopf.disabled = laeuft > 0;
    return frageFehler(falsch, dateiFehlt(falsch));
  }
  const abgeschickt = quiz.fragen.slice();
  try {
    const antwort = await fetch("/api/lehrkraft/speichern", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify(fuerServer(abgeschickt)),
    }).catch(() => { throw new Error("Keine Verbindung zum Quiz-Programm. Es ist noch nichts gespeichert."); });
    const inhalt = await antwort.json().catch(() => ({}));
    if (antwort.status === 401) throw neuAnmelden();
    if (!antwort.ok) {
      geaendert = true;
      if (inhalt.frage !== undefined) return frageFehler(abgeschickt[inhalt.frage], inhalt.fehler);
      throw new Error(inhalt.fehler || "Das Speichern hat nicht geklappt.");
    }
    quiz.datei = inhalt.datei; quiz.stand = inhalt.stand;
    history.replaceState(null, "", "/lehrkraft/editor?datei=" + encodeURIComponent(quiz.datei));
    if (fehlerFrage) { fehlerFrage = null; zeichnen(); }
    loeschknopf();
    melden(geaendert ? "Gespeichert, danach noch geändert." : "✓ Gespeichert");
  } catch (e) {
    geaendert = true;
    melden(e.knoten || e.message, true);
  } finally { speicherknopf.disabled = laeuft > 0; demoText(); }
}

function frageFehler(f, text) {
  if (textmodus) return melden("Noch nicht gespeichert. Frage " + (quiz.fragen.indexOf(f) + 1) + ": " + text.replace(/[.!]?$/, "."), true);
  fehlerFrage = f;
  f.fehler = text.replace(/[.!]?$/, ".");
  oeffnen(f);
  melden("Noch nicht gespeichert: Frage " + (quiz.fragen.indexOf(f) + 1) + " ist nicht vollständig.", true);
}

const loeschen = el("div", {});
function loeschknopf(frage) {
  loeschen.replaceChildren(...(!quiz.datei ? [] : [el("button", {
    type: "button", class: "klein", onclick: async () => {
      if (!frage) { loeschknopf(true); return loeschen.firstChild.focus(); }
      try {
        await senden("/api/lehrkraft/loeschen", { datei: quiz.datei });
        geaendert = false;
        location.href = "/lehrkraft";
      } catch (e) { melden(e.message, true); }
    },
  }, frage ? "Wirklich das ganze Quiz löschen?" : "Quiz löschen")]));
}

// Vorschläge beim Tippen, damit nicht „Mathe“ und „Mathematik“ nebeneinander entstehen
let bekannt = {};
const vorschlaege = (id) => el("datalist", { id }, (bekannt[id] || []).map((w) => el("option", { value: w })));

function aufbauen() {
  titel.value = quiz.titel;
  demoText();
  zeigen(
    el("header", { class: "kopf speicherkopf" }, el("a", { href: "/lehrkraft" }, "← Quizze"), quizname,
      el("span", { class: "schub" }), modusKnopf(), status, demoknopf, speicherknopf),
    textmodus ? el("div", { class: "geteilt textseite" }, textansicht()) : el("div", { class: "geteilt bearbeiten" }, liste, bereich));
  listeZeichnen();
  if (!textmodus) zeichnen();
}

function quizfelder() {
  loeschknopf();
  return el("section", {},
    el("h1", {}, quiz.datei ? "Titel und Einstellungen" : "Neues Quiz"),
    el("label", { for: "titel", class: "feld" }, "Titel"), titel,
    el("div", { class: "zahlen gleich" },
      el("div", {}, el("label", { for: "fach", class: "feld" }, "Fach (freiwillig)"), eingabe(quiz, "fach", "fach", { list: "faecher", maxlength: 40 })),
      el("div", {}, el("label", { for: "klasse", class: "feld" }, "Klasse (freiwillig)"), eingabe(quiz, "klasse", "klasse", { list: "klassen", maxlength: 60, placeholder: "z. B. 7 oder 7a, 7b" }))),
    vorschlaege("faecher"), vorschlaege("klassen"),
    spielregeln(),
    el("div", { class: "aktionen" }, !quiz.fragen.length && el("button", { type: "button", class: "haupt", onclick: () => oeffnen("neu", "art-auswahl") }, "＋ Erste Frage hinzufügen"), loeschen));
}

(async () => {
  bekannt = await fetch("/api/lehrkraft/faecher").then((a) => (a.ok ? a.json() : {})).catch(() => ({}));
  if (quiz.datei) {
    const antwort = await fetch("/api/lehrkraft/quiz?datei=" + encodeURIComponent(quiz.datei)).catch(() => null);
    const inhalt = antwort ? await antwort.json().catch(() => ({})) : {};
    if (!antwort || !antwort.ok) {
      return zeigen(el("h1", {}, "Das Quiz lässt sich nicht öffnen"),
        el("p", { class: "fehler" }, inhalt.fehler || "Keine Verbindung zum Quiz-Programm."),
        el("p", {}, el("a", { href: "/lehrkraft", class: "knopf" }, "← Zur Quiz-Auswahl")));
    }
    quiz = { ...inhalt, notizen: inhalt.notizen || [], fragen: inhalt.fragen.map(vomServer) };
  }
  // Vom Fragenpool her: neues Quiz mit den angekreuzten Fragen
  const ausPool = (adresse.get("pool") || "").split(",").filter(Boolean);
  let fehler = "";
  if (!quiz.datei && ausPool.length) {
    try {
      const { pool } = await holen("/api/lehrkraft/fragen");
      quiz.fragen = pool.filter((p) => ausPool.includes(p.id)).map((p) => vomServer(p.frage));
    } catch (e) { fehler = e.knoten || e.message; }
  }
  const importiert = adresse.get("import") && sessionStorage.getItem("importtext");
  sessionStorage.removeItem("importtext");
  if (importiert) {
    textOeffnen(importiert);
    merken();
    return;
  }
  if (quiz.datei && quiz.fragen.length) aktiv = quiz.fragen[Number(adresse.get("frage")) - 1] || quiz.fragen[0];
  aufbauen();
  if (quiz.fragen.length && !quiz.datei) merken();
  if (adresse.get("ansicht") === "text") return zumText();
  if (fehler) melden(fehler, true);
  if (!quiz.datei) titel.focus();
})();
