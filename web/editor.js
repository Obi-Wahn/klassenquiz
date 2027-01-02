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

// ---------- Entwurf ----------

let entwurfName = quiz.datei || adresse.get("entwurf") || "neu-" + Date.now().toString(36);
let entwurfUhr = 0;
const offeneAenderung = "Noch nicht gespeichert.";

function entwurfSichern() {
  clearTimeout(entwurfUhr);
  const { datei, stand, titel, fach, klasse, zeit, ohneTempo, notizen } = quiz;
  const da = entwurfSchreiben(entwurfName, { zeit: Date.now(), text: textmodus ? textbox.value : null,
    quiz: { datei, stand, titel, fach, klasse, zeit, ohneTempo, notizen, fragen: quiz.fragen.map(entwurfsfrage) } });
  // Nach dem Neuladen geht ein neues Quiz gleich hier weiter
  if (da && !datei) history.replaceState(null, "", "/lehrkraft/editor?entwurf=" + encodeURIComponent(entwurfName));
  if (da && status.textContent === offeneAenderung) melden("Noch nicht gespeichert, Entwurf gesichert.");
}

const entwurfsfrage = ({ laedt, tonLaedt, fehler, ...f }) => f;
const ausEntwurf = (f) => ({ ...neueFrage(f.art), ...f, id: naechsteId++ });

function entwurfWeg() {
  clearTimeout(entwurfUhr);
  entwurfLoeschen(entwurfName);
}

// Hat sich das Quiz seitdem geändert oder fehlt es, wird der Entwurf ein neues Quiz. So überschreibt er nichts.
function entwurfOeffnen(e, passt) {
  quiz = { ...e.quiz, fragen: e.quiz.fragen.map(ausEntwurf) };
  if (!passt && quiz.datei) {
    entwurfLoeschen(entwurfName);
    quiz.datei = quiz.stand = "";
    if (quiz.titel) quiz.titel += " (Entwurf)";
    entwurfName = "neu-" + Date.now().toString(36);
    if (e.text) e.text = e.text.replace(/^(\s*titel:.*?)\s*$/im, "$1 (Entwurf)");
  }
  aktiv = quiz.fragen[0] || "quiz";
  if (e.text === null) { aufbauen(); zeichnen(); } else textOeffnen(e.text);
  merken();
}

function entwurfAnbieten(e, passt, ohne) {
  zeigen(el("header", { class: "kopf" }, el("a", { href: "/lehrkraft" }, "← Quizze"), el("span", { class: "schub" }), modusKnopf()),
    el("section", { class: "mitte" }, el("h1", {}, "Hier liegt noch ein Entwurf"),
      el("p", {}, "„" + (e.quiz.titel || "Ohne Titel") + "“, " + entwurfZeit(e.zeit) + ". Diese Änderungen sind noch nicht gespeichert."),
      !passt && el("p", {}, "Das gespeicherte Quiz wurde danach geändert. Der Entwurf öffnet sich deshalb als eigenes neues Quiz."),
      el("div", { class: "uebenwahl" },
        el("button", { type: "button", class: "haupt", onclick: () => entwurfOeffnen(e, passt) }, "Entwurf weiterschreiben"),
        el("button", { type: "button", onclick: () => { entwurfWeg(); ohne(); } }, "Entwurf verwerfen und Quiz öffnen"))));
}

// Schließt das iPad den Tab im Hintergrund, kommt kein beforeunload
const sofortSichern = () => { if (geaendert) entwurfSichern(); };
window.addEventListener("pagehide", sofortSichern);
document.addEventListener("visibilitychange", () => { if (document.hidden) sofortSichern(); });
window.addEventListener("beforeunload", (e) => { if (geaendert) e.preventDefault(); });

function merken() {
  geaendert = true;
  demoText();
  if (sicher) { sicher = ""; zeichnen(); }
  if (!textmodus) listeZeichnen();
  melden(offeneAenderung);
  clearTimeout(entwurfUhr);
  entwurfUhr = setTimeout(entwurfSichern, 600);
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
    el("li", {}, listenknopf(f, i + 1, f.text || "Noch ohne Text", arten[f.art], fehlerFrage === f), quiz.fragen.length > 1 && griff())));
  sortierbar(fragen, (von, nach) => {
    quiz.fragen.splice(nach, 0, ...quiz.fragen.splice(von, 1));
    merken(); zeichnen();
  });
  liste.replaceChildren(umschalter(),
    listenknopf("quiz", "", "Titel und Einstellungen", "Fach, Klasse, Zeitlimit"), fragen,
    el("button", { type: "button", class: "breit", id: "dazu", onclick: () => oeffnen("neu", "art-auswahl") }, "＋ Frage hinzufügen"),
    el("button", { type: "button", class: "breit", id: "ausPool", onclick: () => { oeffnen("neu"); poolOeffnen(); } }, "＋ Aus dem Fragenpool"),
    el("button", { type: "button", class: "breit", id: "ausQuiz", onclick: () => { oeffnen("neu"); quizWaehlen(); } }, "＋ Aus einem anderen Quiz"));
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
  bild: "Eine Frage zu einem Bild", text: "Ein Wort oder einen Namen schreiben", reihenfolge: "In die richtige Folge bringen", zeitstrahl: "Ereignisse zeitlich ordnen",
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
      el("button", { type: "button", class: "klein", id: id + "doppelt", disabled: f.laedt || f.tonLaedt, onclick: () => {
        const kopie = ausEntwurf(JSON.parse(JSON.stringify(entwurfsfrage(f))));
        quiz.fragen.splice(nr + 1, 0, kopie);
        aktiv = kopie;
        merken();
        oeffnen(kopie, "f" + kopie.id + "text");
      } }, "Duplizieren"),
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
  poolbereich.replaceChildren(el("section", { class: "karte", "aria-label": "Fragenpool" }, uebernahme(pool, "ausPool")));
  poolbereich.scrollIntoView({ block: "nearest" });
}

// Fragen zum Ankreuzen, für den Pool und für andere Quizze. knopf bekommt nach „Abbrechen“ den Fokus.
function uebernahme(pool, knopf) {
  const gewaehlt = new Set();
  const zu = () => { poolbereich.replaceChildren(); document.getElementById(knopf).focus(); };
  const dazu = el("button", { type: "button", class: "haupt", disabled: true, onclick: () => {
    frageDazu(...pool.filter((p) => gewaehlt.has(p.id)).map((p) => vomServer(p.frage)));
  } }, "Übernehmen");
  return el("div", {},
    poolliste(pool, gewaehlt, () => {
      dazu.disabled = !gewaehlt.size;
      dazu.textContent = gewaehlt.size ? mehrzahl(gewaehlt.size, "Frage", "Fragen") + " übernehmen" : "Übernehmen";
    }),
    el("div", { class: "aktionen" }, dazu, el("button", { type: "button", onclick: zu }, "Abbrechen")));
}

// ---------- Aus einem anderen Quiz ----------

async function quizWaehlen() {
  const fragen = el("div", {}), fehlt = (e) => el("p", { class: "fehler", role: "alert" }, e.knoten || e.message);
  let quizze;
  try {
    quizze = (await holen("/api/lehrkraft/quizze")).quizze.filter((q) => q.datei !== quiz.datei);
    if (!quizze.length) throw new Error("Es gibt noch kein anderes Quiz.");
  } catch (e) { return poolbereich.replaceChildren(fehlt(e)); }
  const wahl = el("select", { id: "quizwahl", onchange: async () => {
    const datei = wahl.value;
    fragen.replaceChildren();
    if (!datei) return;
    let neu;
    try {
      const inhalt = await holen("/api/lehrkraft/quiz?datei=" + encodeURIComponent(datei));
      neu = uebernahme(inhalt.fragen.map((frage, i) => ({ id: "quiz" + i, frage })), "ausQuiz");
    } catch (e) { neu = fehlt(e); }
    if (wahl.value === datei) fragen.replaceChildren(neu); // inzwischen kann ein anderes gewählt sein
  } }, el("option", { value: "" }, "Bitte auswählen …"),
  quizze.map((q) => el("option", { value: q.datei }, [q.titel, q.fach, q.klasse && "Klasse " + q.klasse].filter(Boolean).join(" · "))));
  poolbereich.replaceChildren(el("section", { class: "karte", "aria-label": "Anderes Quiz" },
    el("label", { class: "feld", for: "quizwahl" }, "Aus welchem Quiz?"), wahl,
    el("p", { class: "leise" }, "Die Fragen werden kopiert, das andere Quiz bleibt, wie es ist."), fragen));
  poolbereich.scrollIntoView({ block: "nearest" });
  wahl.focus();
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
    entwurfWeg();
    entwurfName = quiz.datei;
    if (geaendert) entwurfSichern(); // beim Speichern weitergetippt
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
        entwurfWeg();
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
  let angemeldet = true;
  bekannt = await fetch("/api/lehrkraft/faecher").then((a) => { angemeldet = a.status !== 401; return a.ok ? a.json() : {}; }).catch(() => ({}));
  const e = entwurfLesen(entwurfName);
  const sofort = Boolean(e && adresse.get("entwurf")); // auf der Seite der Lehrkraft oder durch Neuladen gewählt
  if (e && !angemeldet) { // die Lösungen im Entwurf sind nur für die Lehrkraft
    return zeigen(el("h1", {}, "Bitte neu anmelden"), el("p", {}, "Dein Entwurf bleibt erhalten."),
      el("p", {}, el("a", { href: "/lehrkraft", class: "knopf" }, "Zur Anmeldung")));
  }
  if (e && !quiz.datei) return entwurfOeffnen(e, true);
  if (quiz.datei) {
    const antwort = await fetch("/api/lehrkraft/quiz?datei=" + encodeURIComponent(quiz.datei)).catch(() => null);
    const inhalt = antwort ? await antwort.json().catch(() => ({})) : {};
    if (e && antwort && [404, 409].includes(antwort.status)) return entwurfOeffnen(e, false); // gelöscht oder unlesbar
    if (!antwort || !antwort.ok) {
      return zeigen(el("h1", {}, "Das Quiz lässt sich nicht öffnen"),
        el("p", { class: "fehler" }, inhalt.fehler || "Keine Verbindung zum Quiz-Programm."),
        el("p", {}, el("a", { href: "/lehrkraft", class: "knopf" }, "← Zur Quiz-Auswahl")));
    }
    quiz = { ...inhalt, notizen: inhalt.notizen || [], fragen: inhalt.fragen.map(vomServer) };
    if (e) {
      const passt = e.quiz.stand === inhalt.stand;
      return sofort && passt ? entwurfOeffnen(e, true) : entwurfAnbieten(e, passt, oeffnenOhne);
    }
  }
  return oeffnenOhne();
})();

async function oeffnenOhne() {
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
}
